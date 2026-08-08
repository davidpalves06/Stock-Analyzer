package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// CompanyFileStore stores company documents as JSON files in a directory.
type CompanyFileStore struct {
	directory string
}

// NewCompanyFileStore creates a file store rooted at directory.
func NewCompanyFileStore(directory string) *CompanyFileStore {
	return &CompanyFileStore{directory: directory}
}

// Save writes a company's JSON document to {ticker}.json.
func (s *CompanyFileStore) Save(ticker string, document []byte) error {
	path, err := s.documentPath(ticker)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(s.directory, 0o755); err != nil {
		return fmt.Errorf("create company document directory: %w", err)
	}

	temporary, err := os.CreateTemp(s.directory, ".company-*.json")
	if err != nil {
		return fmt.Errorf("create temporary company document: %w", err)
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)

	if err := temporary.Chmod(0o644); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("set company document permissions: %w", err)
	}
	if _, err := temporary.Write(document); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("write company document: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close temporary company document: %w", err)
	}
	if err := os.Rename(temporaryPath, path); err != nil {
		return fmt.Errorf("save company document: %w", err)
	}

	return nil
}

// Load retrieves a company's JSON document from {ticker}.json.
func (s *CompanyFileStore) Load(ticker string) ([]byte, error) {
	path, err := s.documentPath(ticker)
	if err != nil {
		return nil, err
	}

	document, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read company document: %w", err)
	}

	return document, nil
}

func (s *CompanyFileStore) documentPath(ticker string) (string, error) {
	if ticker == "" || ticker == "." || ticker == ".." || strings.ContainsAny(ticker, `/\\`) {
		return "", fmt.Errorf("invalid ticker for company document: %q", ticker)
	}

	return filepath.Join(s.directory, ticker+".json"), nil
}
