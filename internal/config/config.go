package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml/v2"

	"github.com/metruzanca/advent/internal/fsutil"
)

const FileName = "advent.toml"

type Config struct {
	Version   int      `toml:"version"`
	Languages []string `toml:"languages"`
}

func New() Config {
	return Config{Version: 1}
}

// FindRoot walks up from start looking for an advent.toml file.
func FindRoot(start string) (string, bool) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", false
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, FileName)); err == nil {
			return dir, true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", false
		}
		dir = parent
	}
}

func Load(root string) (Config, error) {
	data, err := os.ReadFile(filepath.Join(root, FileName))
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse %s: %w", FileName, err)
	}
	if cfg.Version == 0 {
		cfg.Version = 1
	}
	for i, name := range cfg.Languages {
		cfg.Languages[i] = NormalizeLanguage(name)
	}
	return cfg, nil
}

func Save(root string, cfg Config) error {
	if cfg.Version == 0 {
		cfg.Version = 1
	}
	data, err := toml.Marshal(cfg)
	if err != nil {
		return err
	}
	return fsutil.WriteAtomic(filepath.Join(root, FileName), data, 0o644)
}

// AddLanguage appends a language if it is not already present.
func (c *Config) AddLanguage(name string) bool {
	name = NormalizeLanguage(name)
	for _, existing := range c.Languages {
		if existing == name {
			return false
		}
	}
	c.Languages = append(c.Languages, name)
	return true
}

func (c Config) HasLanguage(name string) bool {
	name = NormalizeLanguage(name)
	for _, existing := range c.Languages {
		if existing == name {
			return true
		}
	}
	return false
}

func NormalizeLanguage(name string) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "go", "golang":
		return "go"
	case "gleam":
		return "gleam"
	case "js", "javascript", "node", "nodejs":
		return "js"
	default:
		return strings.ToLower(strings.TrimSpace(name))
	}
}

func KnownLanguage(name string) bool {
	switch NormalizeLanguage(name) {
	case "go", "gleam", "js":
		return true
	default:
		return false
	}
}

func ValidateLanguage(name string) error {
	if !KnownLanguage(name) {
		return fmt.Errorf("unsupported language %q (expected go, gleam, or js)", name)
	}
	return nil
}

func ResolveLanguages(cfg Config, requested []string) ([]string, error) {
	if len(requested) == 0 {
		if len(cfg.Languages) == 0 {
			return nil, errors.New("no languages initialized; run `advent init <go|gleam|js>` first")
		}
		for _, name := range cfg.Languages {
			if err := ValidateLanguage(name); err != nil {
				return nil, fmt.Errorf("invalid language %q in %s", name, FileName)
			}
		}
		return append([]string(nil), cfg.Languages...), nil
	}
	seen := make(map[string]bool, len(requested))
	var out []string
	for _, name := range requested {
		name = NormalizeLanguage(name)
		if err := ValidateLanguage(name); err != nil {
			return nil, err
		}
		if !cfg.HasLanguage(name) {
			return nil, fmt.Errorf("language %q is not initialized in %s", name, FileName)
		}
		if seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, name)
	}
	return out, nil
}
