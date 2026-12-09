package storage

import (
	"errors"
	"uuid"
)

var (
	ErrDossierNotFound = errors.New("Dossier not found")
)

type EvidencePlace interface {
	EvidenceDirectory() string
}

type SaverEvidencePlace interface {
	EvidencePlace
	Saver
}

type StorageDSN interface {
	DSN() string
}

type Storage interface {
	EvidencePlace
	StorageDSN
	DossierRepo
	Saver
}

type DossierRepo interface {
	GetDossier(ID DossierID) (Dossier, error)
}

type Saver interface {
	Save(Dossier) error
}

type DossierID uuid.UUID

func (i DossierID) String() string {
	return uuid.UUID(i).String()
}

type Dossier interface {
	ID() DossierID
	Name() string
	Description() string
	ThreatLevel() int
	Vulnerabilities() []string
	EvidenceFiles() []string
}
