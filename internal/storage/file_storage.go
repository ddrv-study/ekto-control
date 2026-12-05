package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type FileStorage struct {
	storageDSN        string
	evidenceDirectory string
	dosiersDirectory  string
}

func NewFileStorage(directory string) (*FileStorage, error) {
	path, err := filepath.Abs(directory)
	if err != nil {
		return nil, err
	}

	// TODO подготовить каталоги
	return &FileStorage{
		storageDSN:        fmt.Sprintf("fs://%s", path),
		evidenceDirectory: filepath.Join(path, "evidences"),
		dosiersDirectory:  filepath.Join(path, "dosiers"),
	}, nil
}

func (s *FileStorage) EvidenceDirectory() string {
	return s.evidenceDirectory
}

func (s *FileStorage) DSN() string {
	return s.storageDSN
}

func (s *FileStorage) Save(dosier Dosier) error {

	path := s.filename(dosier.ID())

	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC|os.O_EXCL, 0660)
	if err != nil {
		return fmt.Errorf("Can not create file %q: %w", path, err)
	}

	encoder := json.NewEncoder(file)
	entity := dosierDTO{
		Name:           dosier.Name(),
		Description:    dosier.Description(),
		ThreatLevel:    dosier.ThreatLevel(),
		Vulnerabilites: dosier.Vulnerabilites(),
		EvidenceFiles:  dosier.EvidenceFiles(),
	}
	if err := encoder.Encode(entity); err != nil {
		return fmt.Errorf("Can not encode encode dosier %s: %w", dosier.ID().String(), err)
	}

	return nil
}

func (s *FileStorage) filename(dosierID DosierID) string {
	return fmt.Sprintf("%s/%s.json", s.dosiersDirectory, dosierID.String())
}

type dosierDTO struct {
	Name           string   `json:"name"`
	Description    string   `json:"description"`
	ThreatLevel    int      `json:"threat_level"`
	Vulnerabilites []string `json:"vulnerabilites"`
	EvidenceFiles  []string `json:"evidence_files"`
}
