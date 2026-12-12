package upload

import (
	"ekto-control/internal/analytics"
	"ekto-control/internal/api/response"
	"ekto-control/internal/api/route"
	"ekto-control/internal/storage"
	"errors"
	"log/slog"
	"net/http"
	"uuid"
)

type Handler struct {
	route          *route.Route
	storage        storage.SaverEvidencePlace
	analytics      *analytics.Analytics
	logger         *slog.Logger
	maxRequestSize int64
	maxFileSize    int64
	maxDossierSize int64
	maxMemory      int64
}

func NewHandler(
	route *route.Route,
	storage storage.SaverEvidencePlace,
	analytics *analytics.Analytics,
	logger *slog.Logger,
) http.Handler {
	return &Handler{
		route:          route,
		storage:        storage,
		analytics:      analytics,
		logger:         logger,
		maxRequestSize: 20 << 20,
		maxFileSize:    3 << 20,
		maxDossierSize: 1 << 20,
		maxMemory:      5 << 20,
	}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	r.Body = http.MaxBytesReader(w, r.Body, h.maxRequestSize)
	if err := r.ParseMultipartForm(h.maxMemory); err != nil {
		if errMaxBytes, ok := errors.AsType[*http.MaxBytesError](err); ok {
			h.logger.Debug("request size exceeded or parse error", slog.String("error", errMaxBytes.Error()))
			response.NewTooLargeResponse(uint64(h.maxRequestSize), h.logger).Send(w)
			return
		}

		h.logger.Debug("bad request", slog.String("error", err.Error()))
		response.NewBadRequestResponse(h.logger).Send(w)
		return
	}

	defer r.MultipartForm.RemoveAll()

	formErrors := response.NewFormErrorsResponse(h.logger)
	const evidenceFieldName = "evidence"

	form := NewDossierForm("dossier", h.maxDossierSize, formErrors, h.logger)
	formDTO := form.Parse(r.MultipartForm)

	files := r.MultipartForm.File[evidenceFieldName]
	if len(files) == 0 {
		formErrors.AddError(evidenceFieldName, "Необходимо выбрать хотя бы один файл")
	}
	if len(files) > 10 {
		formErrors.AddError(evidenceFieldName, "Нельза отправлять более 10 файлов за раз")
	}

	if formErrors.HasErrors() {
		formErrors.Send(w)
		return
	}

	uploader := storage.NewUploader(h.storage.EvidenceDirectory(), h.maxFileSize, h.logger)

	// Обрабатываем каждый файл индивидуально (Реализация частичного успеха)
	for _, fileHeader := range files {
		if err := uploader.Upload(fileHeader); err != nil {
			uploader.Clear()
			h.logger.Error("failed to upload file", slog.String("error", err.Error()))

			response.NewInternalServerError(h.logger).Send(w)
			return
		}
	}

	if len(uploader.Success()) == 0 {
		formErrors.AddError(evidenceFieldName, "Не удалось загрузить ни один файл")
	}

	if formErrors.HasErrors() {
		formErrors.Send(w)
		return
	}

	dossier := newCreatedDossier(storage.DossierID(uuid.NewV4()), formDTO, uploader)

	if err := h.storage.Save(ctx, dossier); err != nil {
		h.logger.Error("failed to save dossier", slog.String("error", err.Error()))

		uploader.Clear()

		response.NewInternalServerError(h.logger).Send(w)
		return
	}

	h.analytics.Send(dossier.dossierID, uploader)

	NewDossierResponse(*dossier, h.route, h.logger).Send(w)
}
