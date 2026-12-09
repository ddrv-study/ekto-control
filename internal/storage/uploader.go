package storage

import (
	"fmt"
	"io"
	"log/slog"
	"maps"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"uuid"
)

const (
	EXT_JPG = ".jpg"
	EXT_PNG = ".png"
)

type UploadFail struct {
	filename string
	reason   string
}

func NewUploadFail(filename string, reason string) *UploadFail {
	return &UploadFail{
		filename: filename,
		reason:   reason,
	}
}

func (f *UploadFail) Filename() string {
	return f.filename
}

func (f *UploadFail) Reason() string {
	return f.reason
}

type Uploader struct {
	logger      *slog.Logger
	directory   string
	maxFileSize int64
	success     map[string]int64
	failed      []*UploadFail
}

func NewUploader(directory string, maxFileSize int64, logger *slog.Logger) *Uploader {
	return &Uploader{
		logger:      logger,
		directory:   directory,
		maxFileSize: maxFileSize,
		success:     make(map[string]int64),
		failed:      make([]*UploadFail, 0),
	}
}

func (u *Uploader) Success() []string {
	return slices.Collect(maps.Keys(u.success))
}

func (u *Uploader) Size(filename string) int64 {
	return u.success[filename]
}

func (u *Uploader) Failed() []*UploadFail {
	return u.failed
}

func (u *Uploader) Total() int {
	return len(u.failed) + len(u.success)
}

func (u *Uploader) Clear() {
	for file := range u.success {
		path := fmt.Sprintf("%s/%s", u.directory, file)
		if err := os.Remove(path); err != nil {
			u.logger.Error(
				"Can not remove file",
				slog.String("file", path),
				slog.String("error", err.Error()),
			)
		}
	}
}

func (u *Uploader) Upload(fh *multipart.FileHeader) error {
	// Базовая защита от Path Traversal атак
	filename := filepath.Base(fh.Filename)
	if filename == "" || filename == "." || filename == ".." {
		return fmt.Errorf("invalid file name")
	}

	// Можно проверить что каждый в отдельности файл не весит больше определенного значения.
	if fh.Size == 0 {
		u.fail(filename, "file_empty")
		return nil
	}
	if fh.Size > u.maxFileSize {
		u.fail(filename, "file_too_large")
		return nil
	}

	// Открываем файл
	file, err := fh.Open()
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	// Проверяем MIME-тип по сигнатуре (первые 512 байт).
	// Это защищает от простой подмены расширения, но не от специально сфабрикованных файлов.
	// Для критичных сценариев используйте специализированные библиотеки.
	buffer := make([]byte, 512)
	if _, err := file.Read(buffer); err != nil && err != io.EOF {
		return fmt.Errorf("error reading file header: %w", err)
	}

	// Обязательно возвращаем указатель чтения обратно в начало файла!
	// Иначе мы сохраним картинку без первых 512 байт, и она будет битой.
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return fmt.Errorf("failed to reset file pointer: %w", err)
	}

	mimeType := http.DetectContentType(buffer)
	allowedMime := map[string]string{
		"image/jpeg": EXT_JPG,
		"image/png":  EXT_PNG,
	}
	ext, ok := allowedMime[mimeType]
	if !ok {
		u.fail(filename, "invalid_mime_type")
		return nil
	}

	// Генерируем уникальное имя (UUID), чтобы избежать коллизий при совпадении имен
	uniqueFilename := uuid.NewV4().String() + ext
	path := filepath.Join(u.directory, uniqueFilename)
	tmp := fmt.Sprintf("%s.tmp", path)

	// Создаем файл на диске
	dst, err := os.Create(tmp)
	if err != nil {
		return fmt.Errorf("failed to create file %q on disk: %w", tmp, err)
	}
	defer dst.Close()

	// Копируем данные из оперативной памяти/временного файла в постоянный
	size, err := io.Copy(dst, file)
	if err != nil {
		if rmErr := os.Remove(tmp); rmErr != nil {
			u.logger.Error("failed to remove corrupted file",
				slog.String("path", path),
				slog.String("error", rmErr.Error()),
			)
		}
		return fmt.Errorf("error writing file %q: %w", tmp, err)
	}

	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("Can not rename file %q to %q: %w", tmp, path, err)
	}

	u.success[uniqueFilename] = size
	return nil
}

func (u *Uploader) fail(filename string, reason string) {
	u.failed = append(u.failed, NewUploadFail(filename, reason))
}
