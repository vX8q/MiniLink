package storage

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func TestSQLiteStorage_SaveAndGet(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test_shorty.db")

	s, err := NewSQLiteStorage(dbPath)
	if err != nil {
		t.Fatalf("failed to create sqlite storage: %v", err)
	}
	defer s.Close()

	if err := s.Save("abc123", "https://example.com"); err != nil {
		t.Fatalf("save failed: %v", err)
	}

	got, err := s.Get("abc123")
	if err != nil {
		t.Fatalf("get failed: %v", err)
	}
	if got != "https://example.com" {
		t.Fatalf("expected url https://example.com, got %s", got)
	}
}

func TestSQLiteStorage_GetNotFound(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test_shorty.db")

	s, err := NewSQLiteStorage(dbPath)
	if err != nil {
		t.Fatalf("failed to create sqlite storage: %v", err)
	}
	defer s.Close()

	_, err = s.Get("missing")
	if err != sql.ErrNoRows {
		t.Fatalf("expected sql.ErrNoRows, got %v", err)
	}
}
