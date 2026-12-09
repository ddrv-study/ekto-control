package response

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

type FormErrorsResponse struct {
	logger *slog.Logger
	errs   map[string][]string
}

func NewFormErrorsResponse(logger *slog.Logger) *FormErrorsResponse {
	return &FormErrorsResponse{
		logger: logger,
		errs:   make(map[string][]string),
	}
}

func (r *FormErrorsResponse) AddError(field string, message string) {
	if _, ok := r.errs[field]; ok {
		r.errs[field] = append(r.errs[field], message)
		return
	}
	r.errs[field] = []string{message}
}

func (r *FormErrorsResponse) HasErrors() bool {
	return len(r.errs) > 0
}

func (r *FormErrorsResponse) Send(w http.ResponseWriter) {
	body := struct {
		Status  string              `json:"status"`
		Message string              `json:"message"`
		Fields  map[string][]string `json:"fields"`
	}{
		Status:  "fail",
		Message: "Ошибка данных",
		Fields:  r.errs,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		r.logger.Error("can not write response 400", slog.String("error", err.Error()))
	}
}
