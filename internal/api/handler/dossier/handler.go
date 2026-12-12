package dossier

import (
	"ekto-control/internal/api/response"
	"ekto-control/internal/api/route"
	"ekto-control/internal/storage"
	"errors"
	"log/slog"
	"net/http"
	"uuid"
)

type Handler struct {
	route   *route.Route
	storage storage.DossierRepo
	logger  *slog.Logger
}

func NewHandler(route *route.Route, storage storage.DossierRepo, logger *slog.Logger) http.Handler {
	return &Handler{
		route:   route,
		storage: storage,
		logger:  logger,
	}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rawUUID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		response.NewNotFoundError(h.logger).Send(w)
		return
	}

	ctx := r.Context()
	dossier, err := h.storage.GetDossier(ctx, storage.DossierID(rawUUID))
	if err != nil {
		if errors.Is(err, storage.ErrDossierNotFound) {
			response.NewNotFoundError(h.logger).Send(w)
			return
		}

		response.NewInternalServerError(h.logger).Send(w)
		return
	}

	response := NewDossierResponse(dossier, h.route)
	if err := response.Send(w); err != nil {
		h.logger.Error("failed to send JSON response", slog.String("error", err.Error()))
	}
}
