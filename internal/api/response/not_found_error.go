package response

import (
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

	if err := Write(w, http.StatusNotFound, body, ""); err != nil {
		r.logger.Error("can not write response 500", slog.String("error", err.Error()))
	}
}
