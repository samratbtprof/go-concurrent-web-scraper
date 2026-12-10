// This file contains unit tests for the config package.
// It verifies default values, configuration validation, JSON loading,
// and the handling of invalid or incomplete configuration files.

package config

import (
	"os"
	"path/filepath"
	"testing"
)

// TestDefault verifies that Default returns the documented application defaults.
func TestDefault(t *testing.T) {
	cfg := Default()

	if cfg.WorkerCount != 5 {
		t.Errorf("WorkerCount = %d, want 5", cfg.WorkerCount)
	}

	if cfg.RequestTimeoutSeconds != 15 {
		t.Errorf("RequestTimeoutSeconds = %d, want 15", cfg.RequestTimeoutSeconds)
	}

	if cfg.MaxRetries != 3 {
		t.Errorf("MaxRetries = %d, want 3", cfg.MaxRetries)
	}

	if cfg.PerHostRequestIntervalSeconds != 1 {
		t.Errorf("PerHostRequestIntervalSeconds = %d, want 1", cfg.PerHostRequestIntervalSeconds)
	}

	if cfg.UserAgent != "GoConcurrentWebScraper/1.0" {
		t.Errorf("UserAgent = %q, unexpected default", cfg.UserAgent)
	}

	if cfg.OutputFormat != "json" {
		t.Errorf("OutputFormat = %q, want json", cfg.OutputFormat)
	}

	if cfg.OutputDestination != "stdout" {
		t.Errorf("OutputDestination = %q, want stdout", cfg.OutputDestination)
	}
}

// TestValidateRejectsInvalidWorkerCount verifies that validation rejects a worker count of zero.
func TestValidateRejectsInvalidWorkerCount(t *testing.T) {
	cfg := Default()
	cfg.WorkerCount = 0

	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate() expected an error for worker_count = 0")
	}
}

// TestLoadPartialJSONPreservesDefaults verifies that omitted JSON fields retain their default values.
func TestLoadPartialJSONPreservesDefaults(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "config.json")

	content := `{"worker_count": 8}`

	if err := os.WriteFile(configPath, []byte(content), 0600); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	cfg, err := Load(configPath)
	if err != nil {
		t.Fatalf("Load() returned unexpected error: %v", err)
	}

	if cfg.WorkerCount != 8 {
		t.Errorf("WorkerCount = %d, want 8", cfg.WorkerCount)
	}

	if cfg.RequestTimeoutSeconds != 15 {
		t.Errorf("RequestTimeoutSeconds = %d, want default 15", cfg.RequestTimeoutSeconds)
	}
}

// TestLoadRejectsUnknownJSONField verifies that loading fails when the JSON contains an unsupported field.
func TestLoadRejectsUnknownJSONField(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "config.json")

	content := `{"worker_count": 8, "unknown_setting": true}`

	if err := os.WriteFile(configPath, []byte(content), 0600); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	_, err := Load(configPath)
	if err == nil {
		t.Fatal("Load() expected an error for an unknown JSON field")
	}
}

// TestLoadRejectsInvalidConfiguration verifies that loading fails when decoded values do not pass validation.
func TestLoadRejectsInvalidConfiguration(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "config.json")

	content := `{"worker_count": 0}`

	if err := os.WriteFile(configPath, []byte(content), 0600); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	_, err := Load(configPath)
	if err == nil {
		t.Fatal("Load() expected an error for invalid configuration")
	}
}

// TestLoadRejectsMalformedJSON verifies that loading fails when the configuration file contains invalid JSON syntax.
func TestLoadRejectsMalformedJSON(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "config.json")

	content := `{"worker_count":`

	if err := os.WriteFile(configPath, []byte(content), 0600); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	_, err := Load(configPath)
	if err == nil {
		t.Fatal("Load() expected an error for malformed JSON")
	}
}

// TestLoadRejectsEmptyFile verifies that loading fails when the configuration file is empty.
func TestLoadRejectsEmptyFile(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "config.json")

	if err := os.WriteFile(configPath, []byte(""), 0600); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	_, err := Load(configPath)
	if err == nil {
		t.Fatal("Load() expected an error for an empty file")
	}
}

// TestLoadRejectsMultipleJSONDocuments verifies that loading accepts exactly one JSON document.
func TestLoadRejectsMultipleJSONDocuments(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "config.json")

	content := `{"worker_count": 8} {"worker_count": 10}`

	if err := os.WriteFile(configPath, []byte(content), 0600); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	_, err := Load(configPath)
	if err == nil {
		t.Fatal("Load() expected an error for multiple JSON documents")
	}
}

// TestLoadRejectsMissingFile verifies that loading returns an error when the requested file does not exist.
func TestLoadRejectsMissingFile(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "missing.json")

	_, err := Load(configPath)
	if err == nil {
		t.Fatal("Load() expected an error for a missing file")
	}
}

// TestValidateRejectsNegativeRetries verifies that validation rejects a negative retry count.
func TestValidateRejectsNegativeRetries(t *testing.T) {
	cfg := Default()
	cfg.MaxRetries = -1

	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate() expected an error for negative max_retries")
	}
}
