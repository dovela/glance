package lib

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfigMissingFileReturnsDefault(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.json")
	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig returned unexpected error: %v", err)
	}
	if cfg.RightMargin != 0 {
		t.Fatalf("expected RightMargin 0, got %d", cfg.RightMargin)
	}
}

func TestSaveAndLoadConfigRoundtrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".glance", "config.json")
	want := Config{RightMargin: 12}

	if err := SaveConfig(path, want); err != nil {
		t.Fatalf("SaveConfig failed: %v", err)
	}

	got, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	if got != want {
		t.Fatalf("config mismatch: got %+v, want %+v", got, want)
	}
}

func TestConfigClampsNegativeRightMargin(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")

	if err := SaveConfig(path, Config{RightMargin: -8}); err != nil {
		t.Fatalf("SaveConfig failed: %v", err)
	}
	got, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	if got.RightMargin != 0 {
		t.Fatalf("expected clamped RightMargin 0 after save, got %d", got.RightMargin)
	}

	if err := os.WriteFile(path, []byte(`{"right_margin": -5}`), 0644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	got, err = LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	if got.RightMargin != 0 {
		t.Fatalf("expected clamped RightMargin 0 on load, got %d", got.RightMargin)
	}
}

func TestLoadConfigInvalidJSONReturnsError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte("{bad json"), 0644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	if _, err := LoadConfig(path); err == nil {
		t.Fatal("expected error for invalid JSON, got nil")
	}
}
