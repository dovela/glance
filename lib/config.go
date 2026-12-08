package lib

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Config stores persistent user preferences for glance.
type Config struct {
	RightMargin int `json:"right_margin"`
}

// DefaultConfigPath returns the path to the user configuration file under ~/.glance.
func DefaultConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".glance", "config.json"), nil
}

// LoadConfig loads the configuration file from path, returning zero defaults if it does not exist.
func LoadConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return Config{RightMargin: 0}, nil
		}
		return Config{}, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}
	if cfg.RightMargin < 0 {
		cfg.RightMargin = 0
	}
	return cfg, nil
}

// SaveConfig atomically persists cfg to path, creating parent directories if needed.
func SaveConfig(path string, cfg Config) error {
	if cfg.RightMargin < 0 {
		cfg.RightMargin = 0
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	tmp, err := os.CreateTemp(dir, "config-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpPath, 0644); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}
