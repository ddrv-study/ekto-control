package handler

import (
	"log/slog"
	"net/http"
)

type GetDosierHandler struct {
	logger *slog.Logger
}

func (h *GetDosierHandler) ServeHTTP(r http.ResponseWriter, w *http.Request) {
}

func NewGetDosierHandler(logger *slog.Logger) *GetDosierHandler {
	return &GetDosierHandler{
		logger: logger,
	}
}
