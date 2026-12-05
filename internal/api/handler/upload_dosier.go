package handler

import (
	"ekto-control/internal/storage"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"uuid"
)

type UploadDosierHandler struct {
	storage        storage.SaverEvidencePlace
	logger         *slog.Logger
	maxRequestSize int64
	maxFileSize    int64
	maxMemory      int64
}

type UploadResponse struct {
	Uploaded     []string `json:"uploaded"`
	URLs         []string `json:"urls"`
	Failed       []string `json:"failed"`
	TotalSuccess int      `json:"total_success"`
	TotalFailed  int      `json:"total_failed"`
}

func NewUploadDosierHandler(storage storage.SaverEvidencePlace, logger *slog.Logger) *UploadDosierHandler {
	return &UploadDosierHandler{
		storage:        storage,
		logger:         logger,
		maxRequestSize: 10 << 20,
		maxFileSize:    5 << 20,
		maxMemory:      3 << 20,
	}
}

func (h *UploadDosierHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, h.maxRequestSize)
	if err := r.ParseMultipartForm(h.maxMemory); err != nil {
		slog.Warn("request size exceeded or parse error", slog.String("error", err.Error()))
		http.Error(w, "Запрос слишком большой или поврежден", http.StatusRequestEntityTooLarge)
		return
	}

	defer r.MultipartForm.RemoveAll()

	dossieers := r.MultipartForm.Value["dossier"]
	if len(dossieers) != 1 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		return
	}

	var form dosierForm

	decoder := json.NewDecoder(strings.NewReader(dossieers[0]))
	if err := decoder.Decode(&form); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		return
	}

	const fieldName = "evidence"

	files := r.MultipartForm.File[fieldName]
	if len(files) == 0 {
		http.Error(w, fmt.Sprintf("Поле '%s' не содержит файлов", fieldName), http.StatusBadRequest)
		return
	}

	response := UploadResponse{
		Uploaded: make([]string, 0),
		URLs:     make([]string, 0),
		Failed:   make([]string, 0),
	}

	// Обрабатываем каждый файл индивидуально (Реализация частичного успеха)
	for _, fileHeader := range files {
		filename, err := h.processSingleFile(fileHeader)
		if err != nil {
			// Если один файл с ошибкой, мы логируем это, добавляем в список Failed и идем дальше!
			slog.Error("error uploading specific file",
				slog.String("filename", fileHeader.Filename),
				slog.String("error", err.Error()),
			)
			response.Failed = append(response.Failed, fileHeader.Filename)
			continue
		}

		// Если успех - сохраняем данные
		response.Uploaded = append(response.Uploaded, filename)
		response.URLs = append(response.URLs, filename)
	}

	// Подбиваем статистику
	response.TotalSuccess = len(response.Uploaded)
	response.TotalFailed = len(response.Failed)

	created := newCreatedDosier(storage.DosierID(uuid.NewV4()), form, response.URLs)

	if err := h.storage.Save(created); err != nil {
		// TODO удалить файлы и вернуть ошибку
	}

	// Формируем JSON-ответ
	w.Header().Set("Content-Type", "application/json")

	// Если ни один файл не загрузился, логично вернуть статус 400 или 422
	if response.TotalSuccess == 0 {
		w.WriteHeader(http.StatusUnprocessableEntity)
	} else {
		w.WriteHeader(http.StatusCreated)
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		slog.Error("failed to send JSON response", slog.String("error", err.Error()))
	}
}

func (h *UploadDosierHandler) processSingleFile(fh *multipart.FileHeader) (string, error) {
	// Базовая защита от Path Traversal атак
	filename := filepath.Base(fh.Filename)
	if filename == "" || filename == "." || filename == ".." {
		return "", fmt.Errorf("invalid file name")
	}

	// Можно проверить что каждый в отдельности файл не весит больше определенного значения.
	if fh.Size > h.maxFileSize {
		return "", fmt.Errorf("file too large: %d bytes", fh.Size)
	}

	// Открываем файл
	file, err := fh.Open()
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	// Проверяем MIME-тип по сигнатуре (первые 512 байт).
	// Это защищает от простой подмены расширения, но не от специально сфабрикованных файлов.
	// Для критичных сценариев используйте специализированные библиотеки.
	buffer := make([]byte, 512)
	if _, err := file.Read(buffer); err != nil && err != io.EOF {
		return "", fmt.Errorf("error reading file header: %w", err)
	}

	// Обязательно возвращаем указатель чтения обратно в начало файла!
	// Иначе мы сохраним картинку без первых 512 байт, и она будет битой.
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return "", fmt.Errorf("failed to reset file pointer: %w", err)
	}

	mimeType := http.DetectContentType(buffer)
	allowedMime := map[string]string{
		"image/jpeg": ".jpg",
		"image/png":  ".png",
	}
	ext, ok := allowedMime[mimeType]
	if !ok {
		return "", fmt.Errorf("fake file detected. expected image, got: %s", mimeType)
	}

	// Генерируем уникальное имя (UUID), чтобы избежать коллизий при совпадении имен
	uniqueFilename := uuid.NewV4().String() + ext
	dstPath := filepath.Join(h.storage.EvidenceDirectory(), uniqueFilename)

	// Создаем файл на диске
	dst, err := os.Create(dstPath)
	if err != nil {
		return "", fmt.Errorf("failed to create file on disk: %w", err)
	}
	defer dst.Close()

	// Копируем данные из оперативной памяти/временного файла в постоянный
	if _, err := io.Copy(dst, file); err != nil {
		if rmErr := os.Remove(dstPath); rmErr != nil {
			slog.Error("failed to remove corrupted file",
				slog.String("path", dstPath),
				slog.String("error", rmErr.Error()),
			)
		}
		return "", fmt.Errorf("error writing file: %w", err)
	}

	return uniqueFilename, nil
}

type dosierForm struct {
	Name           string   `json:"name"`
	Description    string   `json:"description"`
	ThreatLevel    int      `json:"threat_level"`
	Vulnerabilites []string `json:"vulnerabilites"`
}

type createdDosier struct {
	dosierID       storage.DosierID
	name           string
	description    string
	threatLevel    int
	vulnerabilites []string
	evidenceFiles  []string
}

func newCreatedDosier(
	dosierID storage.DosierID,
	formData dosierForm,
	evidenceFiles []string,
) *createdDosier {
	return &createdDosier{
		dosierID:       dosierID,
		name:           formData.Name,
		description:    formData.Description,
		threatLevel:    formData.ThreatLevel,
		vulnerabilites: formData.Vulnerabilites,
		evidenceFiles:  evidenceFiles,
	}
}

func (d *createdDosier) ID() storage.DosierID {
	return d.dosierID
}

func (d *createdDosier) Name() string {
	return d.name
}

func (d *createdDosier) Description() string {
	return d.description
}

func (d *createdDosier) ThreatLevel() int {
	return d.threatLevel
}

func (d *createdDosier) Vulnerabilites() []string {
	return d.vulnerabilites
}

func (d *createdDosier) EvidenceFiles() []string {
	return d.evidenceFiles
}
