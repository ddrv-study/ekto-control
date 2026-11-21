package storage

import (
	"fmt"
	"path/filepath"
	"sync"
)

type FileStorage struct {
	mu                sync.Mutex
	directory         string
	storageDSN        string
	evidenceDirectory string
}

func NewFileStorage(directory string) (*FileStorage, error) {
	path, err := filepath.Abs(directory)
	if err != nil {
		return nil, err
	}

	return &FileStorage{
		directory: path,
	}, nil
}

func (s *FileStorage) EvidenceDirectory() string {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.evidenceDirectory == "" {
		s.evidenceDirectory = filepath.Join(s.directory, "evidences")
	}
	return s.evidenceDirectory
}

func (s *FileStorage) DSN() string {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.storageDSN == "" {
		s.storageDSN = fmt.Sprintf("fs://%s", s.directory)
	}
	return s.storageDSN
}
