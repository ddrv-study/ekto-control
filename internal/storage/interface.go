package storage

import (
	"context"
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
	GetDossier(context.Context, DossierID) (Dossier, error)
}

type Saver interface {
	Save(context.Context, Dossier) error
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
