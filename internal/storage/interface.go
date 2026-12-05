package storage

import "uuid"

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
	Saver
}

type Saver interface {
	Save(Dosier) error
}

type DosierID uuid.UUID

func (i DosierID) String() string {
	return uuid.UUID(i).String()
}

type Dosier interface {
	ID() DosierID
	Name() string
	Description() string
	ThreatLevel() int
	Vulnerabilites() []string
	EvidenceFiles() []string
}
