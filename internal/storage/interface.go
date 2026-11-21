package storage

type EvidencePlace interface {
	EvidenceDirectory() string
}

type StorageDSN interface {
	DSN() string
}

type Storage interface {
	EvidencePlace
	StorageDSN
}
