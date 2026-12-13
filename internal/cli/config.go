package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Config holds optional defaults loaded from ~/.kedorc.json.
type Config struct {
	Jobs      int      `json:"jobs"`
	UserAgent string   `json:"user_agent"`
	Proxy     string   `json:"proxy"`
	Headers   []string `json:"headers"`
	NoColor   bool     `json:"no_color"`
}

// DefaultConfigPath returns ~/.kedorc.json (works on Windows/macOS/Linux).
func DefaultConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, ".kedorc.json")
}

// LoadConfig reads the JSON config if present. Missing file is not an error.
func LoadConfig(path string) (Config, error) {
	var c Config
	if path == "" {
		path = DefaultConfigPath()
	}
	if path == "" {
		return c, nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return c, nil
		}
		return c, err
	}
	if err := json.Unmarshal(b, &c); err != nil {
		return c, err
	}
	return c, nil
}
