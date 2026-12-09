package analytics

import (
	"ekto-control/internal/storage"
	"fmt"
	"math"
)

func Send(dossierID storage.DossierID, uploader *storage.Uploader) {
	fmt.Printf(
		"[ANALYTICS] Dossier ID: %s | Paranormal Index (P): %.2f\n",
		dossierID.String(),
		calculateParonormalIndex(uploader),
	)
}

func calculateParonormalIndex(uploader *storage.Uploader) float64 {
	var sum int64
	for _, filename := range uploader.Success() {
		sum += uploader.Size(filename)
	}
	return math.Sqrt(float64(uploader.Total())) * float64(sum) / math.Pow(1024, 2)
}
