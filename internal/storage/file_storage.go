package storage

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
)

type dossierDTO struct {
	Name            string   `json:"name"`
	Description     string   `json:"description"`
	ThreatLevel     int      `json:"threat_level"`
	Vulnerabilities []string `json:"vulnerabilites"`
	EvidenceFiles   []string `json:"evidence_files"`
}

type FileStorage struct {
	storageDSN        string
	evidenceDirectory string
	dossiersDirectory string
	logger            *slog.Logger
}

func NewFileStorage(directory string, logger *slog.Logger) (*FileStorage, error) {
	path, err := filepath.Abs(directory)
	if err != nil {
		return nil, err
	}
	evidenceDirectory := filepath.Join(path, "evidences")
	dossiersDirectory := filepath.Join(path, "entities")

	if err := prepareDir(path); err != nil {
		return nil, err
	}
	if err := prepareDir(evidenceDirectory); err != nil {
		return nil, err
	}
	if err := prepareDir(dossiersDirectory); err != nil {
		return nil, err
	}

	return &FileStorage{
		storageDSN:        fmt.Sprintf("fs://%s", path),
		evidenceDirectory: evidenceDirectory,
		dossiersDirectory: dossiersDirectory,
		logger:            logger,
	}, nil
}

func (s *FileStorage) EvidenceDirectory() string {
	return s.evidenceDirectory
}

func (s *FileStorage) DSN() string {
	return s.storageDSN
}

func (s *FileStorage) Save(ctx context.Context, dossier Dossier) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	path := s.filename(dossier.ID())
	tmp := fmt.Sprintf("%s.tmp", path)

	file, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC|os.O_EXCL, 0660)
	if err != nil {
		return fmt.Errorf("Can not create file %q: %w", tmp, err)
	}

	entity := dossierDTO{
		Name:            dossier.Name(),
		Description:     dossier.Description(),
		ThreatLevel:     dossier.ThreatLevel(),
		Vulnerabilities: dossier.Vulnerabilities(),
		EvidenceFiles:   dossier.EvidenceFiles(),
	}

	if err := json.MarshalWrite(file, entity, jsontext.WithIndent("  ")); err != nil {
		s.closeFile(file, "Save")
		s.removeFile(tmp, "Save")

		return fmt.Errorf("Can not encode encode dossier %q: %w", dossier.ID().String(), err)
	}
	if err := file.Close(); err != nil {
		s.removeFile(tmp, "Save")
		return fmt.Errorf("cant close file %q: %w", tmp, err)
	}

	if err := os.Rename(tmp, path); err != nil {
		s.removeFile(tmp, "Save")
		return fmt.Errorf("Can not rename file %q to %q: %w", tmp, path, err)
	}

	return nil
}

func (s *FileStorage) GetDossier(ctx context.Context, dossierID DossierID) (Dossier, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	var dossierDTO dossierDTO

	filename := s.filename(dossierID)
	file, err := os.Open(filename)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrDossierNotFound
		}
		return nil, fmt.Errorf("can not get dossier by id = %q : %w", dossierID, err)
	}

	defer s.closeFile(file, "FileStorage.GetDossier()")

	if err := json.UnmarshalRead(file, &dossierDTO); err != nil {
		return nil, fmt.Errorf("can not get dossier by id = %q : %w", dossierID, err)
	}

	return createSavedDossierFromDTO(dossierID, dossierDTO), nil
}

func prepareDir(path string) error {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return os.Mkdir(path, os.ModeDir|0755)
	}
	return nil
}

func (s *FileStorage) filename(dossierID DossierID) string {
	return fmt.Sprintf("%s/%s.json", s.dossiersDirectory, dossierID.String())
}

func (s *FileStorage) closeFile(file *os.File, method string) {
	if err := file.Close(); err != nil {
		s.logger.Error(
			"can not close file",
			slog.String("filename", file.Name()),
			slog.String("error", err.Error()),
			slog.String("in", fmt.Sprintf("storage.FileStorage.%s()", method)),
		)
	}
}

func (s *FileStorage) removeFile(filename string, method string) {
	if err := os.Remove(filename); err != nil {
		s.logger.Error(
			"can not remove file",
			slog.String("filename", filename),
			slog.String("error", err.Error()),
			slog.String("in", fmt.Sprintf("storage.FileStorage.%s()", method)),
		)
	}
}
