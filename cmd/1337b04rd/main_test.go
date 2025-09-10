package main

import (
	"os"
	"testing"
)

func TestConfig(t *testing.T) {
	config := &Config{
		Port:  "8080",
		DbURL: "test://db",
	}

	if config.Port != "8080" {
		t.Errorf("Expected port '8080', got '%s'", config.Port)
	}

	if config.DbURL != "test://db" {
		t.Errorf("Expected DbURL 'test://db', got '%s'", config.DbURL)
	}
}

func TestInitializeStorage(t *testing.T) {
	tmpDir := t.TempDir()
	oldDir, _ := os.Getwd()
	defer os.Chdir(oldDir)
	os.Chdir(tmpDir)

	s3Adapter, err := initializeStorage()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if s3Adapter == nil {
		t.Error("Expected S3 adapter to be created")
	}
}

func TestApplySchema_NoFile(t *testing.T) {
	tmpDir := t.TempDir()
	oldDir, _ := os.Getwd()
	defer os.Chdir(oldDir)
	os.Chdir(tmpDir)

	err := applySchema(nil)
	if err != nil {
		t.Errorf("Expected no error when schema.sql doesn't exist, got %v", err)
	}
}
