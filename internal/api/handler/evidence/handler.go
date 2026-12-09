package evidence

import (
	"ekto-control/internal/api/response"
	"ekto-control/internal/storage"
	"log/slog"
	"net/http"
	"strings"
)

type Handler struct {
	fs     http.FileSystem
	logger *slog.Logger
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	filename := r.PathValue("filename")
	if filename == "" || strings.Contains(filename, "/") {
		response.NewNotFoundError(h.logger).Send(w)
		return
	}

	if !strings.HasSuffix(filename, storage.EXT_JPG) && !strings.HasSuffix(filename, storage.EXT_PNG) {
		response.NewNotFoundError(h.logger).Send(w)
		return
	}

	file, err := h.fs.Open(filename)
	if err != nil {
		response.NewNotFoundError(h.logger).Send(w)
		return
	}

	defer file.Close()

	stat, err := file.Stat()
	if err != nil {
		response.NewNotFoundError(h.logger).Send(w)
		return
	}

	if stat.IsDir() {
		response.NewNotFoundError(h.logger).Send(w)
		return
	}

	http.ServeContent(w, r, filename, stat.ModTime(), file)
}

func NewHandler(place storage.EvidencePlace, logger *slog.Logger) http.Handler {
	return &Handler{
		fs:     http.Dir(place.EvidenceDirectory()),
		logger: logger,
	}
}
