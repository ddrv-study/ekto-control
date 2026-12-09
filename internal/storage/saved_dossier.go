package storage

type savedDossier struct {
	dossierID       DossierID
	name            string
	description     string
	threatLevel     int
	vulnerabilities []string
	evidenceFiles   []string
}

func createSavedDossierFromDTO(dossierID DossierID, dossierDTO dossierDTO) *savedDossier {
	return &savedDossier{
		dossierID:       dossierID,
		name:            dossierDTO.Name,
		description:     dossierDTO.Description,
		threatLevel:     dossierDTO.ThreatLevel,
		vulnerabilities: dossierDTO.Vulnerabilities,
		evidenceFiles:   dossierDTO.EvidenceFiles,
	}
}

func (d *savedDossier) ID() DossierID {
	return d.dossierID
}

func (d *savedDossier) Name() string {
	return d.name
}
func (d *savedDossier) Description() string {
	return d.description
}
func (d *savedDossier) ThreatLevel() int {
	return d.threatLevel
}
func (d *savedDossier) Vulnerabilities() []string {
	return d.vulnerabilities
}
func (d *savedDossier) EvidenceFiles() []string {
	return d.evidenceFiles
}
