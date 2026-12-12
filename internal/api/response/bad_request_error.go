package response

import (
	"log/slog"
	"net/http"
)

type BadRequestResponse struct {
	logger *slog.Logger
}

func NewBadRequestResponse(logger *slog.Logger) *BadRequestResponse {
	return &BadRequestResponse{
		logger: logger,
	}
}

func (r *BadRequestResponse) Send(w http.ResponseWriter) {
	body := struct {
		Status  string `json:"status"`
		Message string `json:"message"`
	}{
		Status:  "fail",
		Message: "Ошибка запроса",
	}

	if err := Write(w, http.StatusBadRequest, body, ""); err != nil {
		r.logger.Error("can not write response 400", slog.String("error", err.Error()))
	}
}
