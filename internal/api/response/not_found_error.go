package response

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

type NotFoundError struct {
	logger *slog.Logger
}

func NewNotFoundError(logger *slog.Logger) *NotFoundError {
	return &NotFoundError{
		logger: logger,
	}
}

func (r *NotFoundError) Send(w http.ResponseWriter) {
	body := struct {
		Status  string `json:"status"`
		Message string `json:"message"`
	}{
		Status:  "fail",
		Message: "Сущность не найдена",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		r.logger.Error("can not write response 500", slog.String("error", err.Error()))
	}
}
