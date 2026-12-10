package response

import (
	"log/slog"
	"net/http"
)

type InternalServerError struct {
	logger *slog.Logger
}

func NewInternalServerError(logger *slog.Logger) *InternalServerError {
	return &InternalServerError{
		logger: logger,
	}
}

func (r *InternalServerError) Send(w http.ResponseWriter) {
	body := struct {
		Status  string `json:"status"`
		Message string `json:"message"`
	}{
		Status:  "fail",
		Message: "Произошла ошибка. Попробуйте позже",
	}

	if err := Write(w, http.StatusInternalServerError, body, ""); err != nil {
		r.logger.Error("can not write response 500", slog.String("error", err.Error()))
	}
}
