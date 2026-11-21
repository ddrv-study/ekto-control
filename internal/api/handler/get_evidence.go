package handler

import (
	"ekto-control/internal/storage"
	"net/http"
)

type GetEvidenceHandler struct {
	handler http.Handler
}

func (h *GetEvidenceHandler) ServeHTTP(r http.ResponseWriter, w *http.Request) {
	h.handler.ServeHTTP(r, w)
}

func NewGetEvidenceHandler(place storage.EvidencePlace, prefix string) *GetEvidenceHandler {
	return &GetEvidenceHandler{
		handler: http.StripPrefix(
			prefix,
			http.FileServer(http.Dir(place.EvidenceDirectory())),
		),
	}
}
