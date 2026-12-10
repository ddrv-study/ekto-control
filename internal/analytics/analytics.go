package analytics

import (
	"ekto-control/internal/storage"
	"fmt"
	"log/slog"
	"math"
)

type Analytics struct {
	logger *slog.Logger
}

func New(logger *slog.Logger) *Analytics {
	return &Analytics{
		logger: logger,
	}
}

func (a *Analytics) Send(dossierID storage.DossierID, uploader *storage.Uploader) {
	fmt.Printf(
		"[ANALYTICS] Dossier ID: %s | Paranormal Index (P): %.2f\n",
		dossierID.String(),
		a.calculateParonormalIndex(uploader),
	)
}

func (a *Analytics) calculateParonormalIndex(uploader *storage.Uploader) float64 {
	var sum int64
	for _, filename := range uploader.Success() {
		sum += uploader.Size(filename)
	}

	a.logger.Debug(
		"paranormal index calculated",
		slog.String("formula", "sqrt(total) * sum(sizes) / pow(1024, 2)"),
		slog.Int("total", uploader.Total()),
		slog.Float64("sqrt(total)", math.Sqrt(float64(uploader.Total()))),
		slog.Int64("sum(sizes)", sum),
		slog.Float64("pow(1024, 2)", math.Pow(1024, 2)),
	)
	return math.Sqrt(float64(uploader.Total())) * float64(sum) / math.Pow(1024, 2)
}
