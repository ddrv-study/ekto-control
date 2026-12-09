package upload

import (
	"ekto-control/internal/api/route"
	"encoding/json"
	"log/slog"
	"net/http"
)

type DossierResponse struct {
	entity createdDossier
	route  *route.Route
	logger *slog.Logger
}

func NewDossierResponse(
	entity createdDossier,
	route *route.Route,
	logger *slog.Logger,
) *DossierResponse {
	return &DossierResponse{
		entity: entity,
		route:  route,
		logger: logger,
	}
}

func (r *DossierResponse) Send(w http.ResponseWriter) {
	statusCode := http.StatusOK
	status := "success"
	needLoaction := true

	if len(r.entity.failed) > 0 {
		statusCode = http.StatusMultiStatus
		status = "partial_success"
		needLoaction = false
	}

	type FailedEvidence struct {
		OriginalFilename string `json:"original_filename"`
		Reason           string `json:"reason"`
	}

	body := struct {
		Status         string           `json:"status"`
		DossierID      string           `json:"dossier_id"`
		SavedEvidence  []string         `json:"saved_evidence"`
		FailedEvidence []FailedEvidence `json:"failed_evidence"`
	}{
		Status:         status,
		DossierID:      r.entity.dossierID.String(),
		SavedEvidence:  make([]string, len(r.entity.evidenceFiles)),
		FailedEvidence: make([]FailedEvidence, len(r.entity.failed)),
	}

	for i, filename := range r.entity.evidenceFiles {
		body.SavedEvidence[i] = r.route.Evidence(filename)
	}
	for i, uploadFail := range r.entity.failed {
		body.FailedEvidence[i] = FailedEvidence{
			OriginalFilename: uploadFail.Filename(),
			Reason:           uploadFail.Reason(),
		}
	}

	w.Header().Set("Content-Type", "application/json")
	if needLoaction {
		w.Header().Set("Location", r.route.Dossier(r.entity.dossierID.String()))
	}
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(body); err != nil {
		r.logger.Error("can not write response 201/207", slog.String("error", err.Error()))
	}
}
