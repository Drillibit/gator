package internal

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func writeTestConfig(t *testing.T, homeDir string, cfg Config) {
	t.Helper()

	data, err := json.Marshal(cfg)
	if err != nil {
		t.Fatalf("marshal config: %v", err)
	}
	configPath := filepath.Join(homeDir, configFileName)
	if err := os.WriteFile(configPath, data, 0644); err != nil {
		t.Fatalf("write config: %v", err)
	}
}

func writeFixtureConfig(t *testing.T, homeDir string) {
	t.Helper()

	fixturePath := filepath.Join("testdata", "gatorconfig.json")
	data, err := os.ReadFile(fixturePath)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	configPath := filepath.Join(homeDir, configFileName)
	if err := os.WriteFile(configPath, data, 0644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
}

func TestReadConfig(t *testing.T) {
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)

	expected := Config{
		Db_url:            "postgres://localhost:5432/test",
		CurrentUserName: "alice",
	}
	writeTestConfig(t, homeDir, expected)

	cfg, err := Read()
	if err != nil {
		t.Fatalf("Read() error: %v", err)
	}

	if cfg.Db_url != expected.Db_url {
		t.Fatalf("Db_url mismatch: got %q want %q", cfg.Db_url, expected.Db_url)
	}
	if cfg.CurrentUserName != expected.CurrentUserName {
		t.Fatalf("CurrentUserName mismatch: got %q want %q", cfg.CurrentUserName, expected.CurrentUserName)
	}
}

func TestReadConfigFromFixture(t *testing.T) {
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)

	writeFixtureConfig(t, homeDir)

	cfg, err := Read()
	if err != nil {
		t.Fatalf("Read() error: %v", err)
	}
	if cfg.Db_url != "postgres://localhost:5432/test" {
		t.Fatalf("Db_url mismatch: got %q want %q", cfg.Db_url, "postgres://localhost:5432/test")
	}
	if cfg.CurrentUserName != "fixture-user" {
		t.Fatalf("CurrentUserName mismatch: got %q want %q", cfg.CurrentUserName, "fixture-user")
	}
}

func TestReadInvalidJSON(t *testing.T) {
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)

	configPath := filepath.Join(homeDir, configFileName)
	if err := os.WriteFile(configPath, []byte("{invalid json"), 0644); err != nil {
		t.Fatalf("write invalid config: %v", err)
	}

	if _, err := Read(); err == nil {
		t.Fatalf("expected error for invalid JSON, got nil")
	}
}

func TestSetUserUpdatesConfig(t *testing.T) {
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)

	cfg := Config{
		Db_url:            "postgres://localhost:5432/test",
		CurrentUserName: "before",
	}
	writeTestConfig(t, homeDir, cfg)

	if err := cfg.SetUser("after"); err != nil {
		t.Fatalf("SetUser() error: %v", err)
	}

	cfg, err := Read()
	if err != nil {
		t.Fatalf("Read() error after SetUser: %v", err)
	}
	if cfg.CurrentUserName != "after" {
		t.Fatalf("CurrentUserName mismatch: got %q want %q", cfg.CurrentUserName, "after")
	}
	if cfg.Db_url != "postgres://localhost:5432/test" {
		t.Fatalf("Db_url mismatch: got %q want %q", cfg.Db_url, "postgres://localhost:5432/test")
	}
}
