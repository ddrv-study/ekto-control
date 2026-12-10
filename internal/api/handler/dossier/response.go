package dossier

import (
	"ekto-control/internal/api/response"
	"ekto-control/internal/api/route"
	"ekto-control/internal/storage"
	"net/http"
)

type DossierResponse struct {
	entity storage.Dossier
	route  *route.Route
}

func NewDossierResponse(entity storage.Dossier, route *route.Route) *DossierResponse {
	return &DossierResponse{
		entity: entity,
		route:  route,
	}
}

func (r *DossierResponse) Send(w http.ResponseWriter) error {
	files := r.entity.EvidenceFiles()
	body := struct {
		ID              string   `json:"id"`
		Name            string   `json:"name"`
		Description     string   `json:"description"`
		ThreatLevel     int      `json:"threat_level"`
		Vulnerabilities []string `json:"vulnerabilities"`
		EvidenceURLs    []string `json:"evidence_urls"`
	}{
		ID:              r.entity.ID().String(),
		Name:            r.entity.Name(),
		Description:     r.entity.Description(),
		ThreatLevel:     r.entity.ThreatLevel(),
		Vulnerabilities: r.entity.Vulnerabilities(),
		EvidenceURLs:    make([]string, len(files)),
	}

	for i, filename := range files {
		body.EvidenceURLs[i] = r.route.Evidence(filename)
	}

	if err := response.Write(w, http.StatusOK, body, ""); err != nil {
		return err
	}
	return nil
}
