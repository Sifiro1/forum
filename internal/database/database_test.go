package database

import (
	"os"
	"testing"
)

func TestMigrate(t *testing.T) {
	tmpDB := "test_forum.db"
	defer os.Remove(tmpDB)
	oldPath := dbPath
	dbPath = tmpDB
	defer func() { dbPath = oldPath }()

	DB = nil
	err := Init()
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	defer Close()

	// Check that categories were seeded
	cats, err := AllCategories()
	if err != nil {
		t.Fatalf("AllCategories: %v", err)
	}
	if len(cats) < 1 {
		t.Error("expected at least one category after seed")
	}
}
