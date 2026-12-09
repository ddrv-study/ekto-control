package upload

import "ekto-control/internal/storage"

func newCreatedDossier(
	dossierID storage.DossierID,
	formDTO DossierFormDTO,
	uploads *storage.Uploader,
) *createdDossier {
	return &createdDossier{
		dossierID:       dossierID,
		name:            formDTO.Name,
		description:     formDTO.Description,
		threatLevel:     formDTO.ThreatLevel,
		vulnerabilities: formDTO.Vulnerabilities,
		evidenceFiles:   uploads.Success(),
		failed:          uploads.Failed(),
	}
}

type createdDossier struct {
	dossierID       storage.DossierID
	name            string
	description     string
	threatLevel     int
	vulnerabilities []string
	evidenceFiles   []string
	failed          []*storage.UploadFail
}

func (d *createdDossier) ID() storage.DossierID {
	return d.dossierID
}

func (d *createdDossier) Name() string {
	return d.name
}

func (d *createdDossier) Description() string {
	return d.description
}

func (d *createdDossier) ThreatLevel() int {
	return d.threatLevel
}

func (d *createdDossier) Vulnerabilities() []string {
	return d.vulnerabilities
}

func (d *createdDossier) EvidenceFiles() []string {
	return d.evidenceFiles
}
