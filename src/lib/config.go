package lib

import (
	"fmt"
	"os"
	"path/filepath"

	"roadkit/src/models"

	"gopkg.in/yaml.v3"
)

// DefaultConfigPaths are checked in order for a config file.
var DefaultConfigPaths = []string{".roadkit.yaml", ".specify/roadkit.yaml"}

// LoadConfig reads config from path. If path is empty, tries DefaultConfigPaths from repo root.
func LoadConfig(repoRoot, path string) (*models.Config, error) {
	if path != "" {
		return loadConfigFile(path)
	}
	for _, p := range DefaultConfigPaths {
		full := filepath.Join(repoRoot, p)
		if _, err := os.Stat(full); err == nil {
			return loadConfigFile(full)
		}
	}
	return nil, fmt.Errorf("config not found: tried %v", DefaultConfigPaths)
}

func loadConfigFile(path string) (*models.Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	var c models.Config
	if err := yaml.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	if c.RateLimitMaxRetries <= 0 {
		c.RateLimitMaxRetries = models.DefaultRateLimitMaxRetries
	}
	return &c, nil
}
