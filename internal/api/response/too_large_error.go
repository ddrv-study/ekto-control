package response

import (
	"ekto-control/internal/humanize"
	"fmt"
	"log/slog"
	"net/http"
)

type TooLargeResponse struct {
	maxSize uint64
	logger  *slog.Logger
}

func NewTooLargeResponse(maxSize uint64, logger *slog.Logger) *TooLargeResponse {
	return &TooLargeResponse{
		maxSize: maxSize,
		logger:  logger,
	}
}

func (r *TooLargeResponse) Send(w http.ResponseWriter) {
	body := struct {
		Status  string `json:"status"`
		Message string `json:"message"`
	}{
		Status:  "fail",
		Message: fmt.Sprintf("Размер запроса превышает %s", humanize.Bytes(r.maxSize)),
	}

	if err := Write(w, http.StatusRequestEntityTooLarge, body, ""); err != nil {
		r.logger.Error("can not write response 413", slog.String("error", err.Error()))
	}
}
