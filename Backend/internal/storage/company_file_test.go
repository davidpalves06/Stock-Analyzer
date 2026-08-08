package storage

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestCompanyFileStoreSaveAndLoad(t *testing.T) {
	store := NewCompanyFileStore(filepath.Join(t.TempDir(), "companies"))
	document := []byte(`{"symbol":"IBM"}`)

	if err := store.Save("IBM", document); err != nil {
		t.Fatalf("save document: %v", err)
	}

	loaded, err := store.Load("IBM")
	if err != nil {
		t.Fatalf("load document: %v", err)
	}
	if !bytes.Equal(loaded, document) {
		t.Fatalf("loaded document = %s, want %s", loaded, document)
	}

	if _, err := os.Stat(filepath.Join(store.directory, "IBM.json")); err != nil {
		t.Fatalf("stat saved document: %v", err)
	}
}

func TestCompanyFileStoreRejectsInvalidTicker(t *testing.T) {
	store := NewCompanyFileStore(t.TempDir())
	for _, ticker := range []string{"", ".", "..", "../IBM", `..\IBM`} {
		t.Run(ticker, func(t *testing.T) {
			if err := store.Save(ticker, []byte(`{}`)); err == nil {
				t.Fatalf("expected invalid ticker error")
			}
		})
	}
}
