package internal

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func writeTestConfig(t *testing.T, homeDir string, cfg *Config) {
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

	expected := &Config{
		Db_url:            "postgres://localhost:5432/test",
		Current_user_name: "alice",
	}
	writeTestConfig(t, homeDir, expected)

	cfg, err := Read()
	if err != nil {
		t.Fatalf("Read() error: %v", err)
	}

	if cfg.Db_url != expected.Db_url {
		t.Fatalf("Db_url mismatch: got %q want %q", cfg.Db_url, expected.Db_url)
	}
	if cfg.Current_user_name != expected.Current_user_name {
		t.Fatalf("Current_user_name mismatch: got %q want %q", cfg.Current_user_name, expected.Current_user_name)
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
	if cfg.Current_user_name != "fixture-user" {
		t.Fatalf("Current_user_name mismatch: got %q want %q", cfg.Current_user_name, "fixture-user")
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

	cfg := &Config{
		Db_url:            "postgres://localhost:5432/test",
		Current_user_name: "before",
	}
	writeTestConfig(t, homeDir, cfg)

	if err := cfg.SetUser("after"); err != nil {
		t.Fatalf("SetUser() error: %v", err)
	}

	cfg, err := Read()
	if err != nil {
		t.Fatalf("Read() error after SetUser: %v", err)
	}
	if cfg.Current_user_name != "after" {
		t.Fatalf("Current_user_name mismatch: got %q want %q", cfg.Current_user_name, "after")
	}
	if cfg.Db_url != "postgres://localhost:5432/test" {
		t.Fatalf("Db_url mismatch: got %q want %q", cfg.Db_url, "postgres://localhost:5432/test")
	}
}
