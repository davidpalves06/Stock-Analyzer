package storage

import (
	"fmt"
	"os"
	"path/filepath"
)

// TradableCompaniesFileStore stores the complete tradable-company CSV.
type TradableCompaniesFileStore struct {
	path      string
	directory string
}

// NewTradableCompaniesFileStore creates a store for tradable-companies.csv
// inside directory.
func NewTradableCompaniesFileStore(directory string) *TradableCompaniesFileStore {
	return &TradableCompaniesFileStore{
		path:      filepath.Join(directory, "tradable-companies.csv"),
		directory: directory,
	}
}

// Save writes the complete tradable-company CSV to disk.
func (s *TradableCompaniesFileStore) Save(document []byte) error {
	if err := os.MkdirAll(s.directory, 0o755); err != nil {
		return fmt.Errorf("create tradable companies directory: %w", err)
	}

	temporary, err := os.CreateTemp(s.directory, ".tradable-companies-*.csv")
	if err != nil {
		return fmt.Errorf("create temporary tradable companies file: %w", err)
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)

	if err := temporary.Chmod(0o644); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("set tradable companies file permissions: %w", err)
	}
	if _, err := temporary.Write(document); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("write tradable companies file: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close temporary tradable companies file: %w", err)
	}
	if err := os.Rename(temporaryPath, s.path); err != nil {
		return fmt.Errorf("save tradable companies file: %w", err)
	}

	return nil
}

// Load retrieves the complete tradable-company CSV from disk.
func (s *TradableCompaniesFileStore) Load() ([]byte, error) {
	document, err := os.ReadFile(s.path)
	if err != nil {
		return nil, fmt.Errorf("read tradable companies file: %w", err)
	}
	return document, nil
}
