package handler

import (
	"log/slog"
	"net/http"
)

type UploadDosierHandler struct {
	logger *slog.Logger
}

func (h *UploadDosierHandler) ServeHTTP(r http.ResponseWriter, w *http.Request) {
}

func NewUploadDosierHandler(logger *slog.Logger) *UploadDosierHandler {
	return &UploadDosierHandler{
		logger: logger,
	}
}
