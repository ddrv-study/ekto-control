package upload

import (
	"ekto-control/internal/api/response"
	"ekto-control/internal/api/route"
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
	statusCode := http.StatusCreated
	status := "success"
	loaction := r.route.Dossier(r.entity.dossierID.String())

	if len(r.entity.failed) > 0 {
		statusCode = http.StatusMultiStatus
		status = "partial_success"
		loaction = ""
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

	if err := response.Write(w, statusCode, body, loaction); err != nil {
		r.logger.Error("can not write response 201/207", slog.String("error", err.Error()))
	}
}
