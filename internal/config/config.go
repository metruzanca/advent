package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"

	"github.com/metruzanca/advent/internal/fsutil"
)

const FileName = "advent.toml"

type DayResult struct {
	Part1   string `toml:"part1,omitempty"`
	Part2   string `toml:"part2,omitempty"`
	ParseNS int64  `toml:"parse_ns,omitempty"`
	Part1NS int64  `toml:"part1_ns,omitempty"`
	Part2NS int64  `toml:"part2_ns,omitempty"`
}

// MarshalTOML keeps each day's result on one compact line, matching the
// gladvent style:
//
//	1 = { part1 = '123', part2 = '456' }
func (d DayResult) MarshalTOML() ([]byte, error) {
	var parts []string
	if d.Part1 != "" {
		quoted, err := tomlString(d.Part1)
		if err != nil {
			return nil, err
		}
		parts = append(parts, "part1 = "+quoted)
	}
	if d.Part2 != "" {
		quoted, err := tomlString(d.Part2)
		if err != nil {
			return nil, err
		}
		parts = append(parts, "part2 = "+quoted)
	}
	if d.ParseNS > 0 {
		parts = append(parts, "parse_ns = "+strconv.FormatInt(d.ParseNS, 10))
	}
	if d.Part1NS > 0 {
		parts = append(parts, "part1_ns = "+strconv.FormatInt(d.Part1NS, 10))
	}
	if d.Part2NS > 0 {
		parts = append(parts, "part2_ns = "+strconv.FormatInt(d.Part2NS, 10))
	}
	if len(parts) == 0 {
		return []byte("{}"), nil
	}
	return []byte("{ " + strings.Join(parts, ", ") + " }"), nil
}

func tomlString(value string) (string, error) {
	data, err := toml.Marshal(map[string]string{"v": value})
	if err != nil {
		return "", err
	}
	line := strings.TrimSpace(string(data))
	quoted := strings.TrimPrefix(line, "v = ")
	if quoted == line {
		return "", fmt.Errorf("could not encode TOML string %q", value)
	}
	return quoted, nil
}

type Config struct {
	Version         int      `toml:"version"`
	Languages       []string `toml:"languages"`
	DefaultLanguage string   `toml:"default_language,omitempty"`
	// Results is keyed by year, language, then day.
	Results map[string]map[string]map[string]DayResult `toml:"results,omitempty"`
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
	cfg.DefaultLanguage = NormalizeLanguage(cfg.DefaultLanguage)
	// Older configs did not have default_language. The first initialized
	// language is the natural default.
	if cfg.DefaultLanguage == "" && len(cfg.Languages) > 0 {
		cfg.DefaultLanguage = cfg.Languages[0]
	}
	return cfg, nil
}

func Save(root string, cfg Config) error {
	if cfg.Version == 0 {
		cfg.Version = 1
	}
	var buf bytes.Buffer
	encoder := toml.NewEncoder(&buf)
	encoder.EnableMarshalerInterface()
	if err := encoder.Encode(cfg); err != nil {
		return err
	}
	return fsutil.WriteAtomic(filepath.Join(root, FileName), buf.Bytes(), 0o644)
}

// AddLanguage appends a language if it is not already present. The first
// language initialized becomes the default.
func (c *Config) AddLanguage(name string) bool {
	name = NormalizeLanguage(name)
	if c.DefaultLanguage == "" {
		if len(c.Languages) > 0 {
			c.DefaultLanguage = c.Languages[0]
		} else {
			c.DefaultLanguage = name
		}
	}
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

func (c *Config) updateResult(year int, lang string, day int, update func(*DayResult)) {
	lang = NormalizeLanguage(lang)
	if c.Results == nil {
		c.Results = make(map[string]map[string]map[string]DayResult)
	}
	yearKey := strconv.Itoa(year)
	if c.Results[yearKey] == nil {
		c.Results[yearKey] = make(map[string]map[string]DayResult)
	}
	if c.Results[yearKey][lang] == nil {
		c.Results[yearKey][lang] = make(map[string]DayResult)
	}
	dayKey := strconv.Itoa(day)
	result := c.Results[yearKey][lang][dayKey]
	update(&result)
	c.Results[yearKey][lang][dayKey] = result
}

// SetResult stores one part's answer for a year, language, and day.
func (c *Config) SetResult(year int, lang string, day, part int, answer string) {
	if part != 1 && part != 2 {
		return
	}
	c.updateResult(year, lang, day, func(result *DayResult) {
		if part == 1 {
			result.Part1 = answer
		} else {
			result.Part2 = answer
		}
	})
}

// SetTiming stores one part's runtime.
func (c *Config) SetTiming(year int, lang string, day, part int, duration time.Duration) {
	if part != 1 && part != 2 {
		return
	}
	c.updateResult(year, lang, day, func(result *DayResult) {
		if part == 1 {
			result.Part1NS = duration.Nanoseconds()
		} else {
			result.Part2NS = duration.Nanoseconds()
		}
	})
}

// SetParseTiming stores the parse step runtime. A zero duration clears it.
func (c *Config) SetParseTiming(year int, lang string, day int, duration time.Duration) {
	c.updateResult(year, lang, day, func(result *DayResult) {
		result.ParseNS = duration.Nanoseconds()
	})
}

func (c Config) dayResult(year int, lang string, day int) (DayResult, bool) {
	lang = NormalizeLanguage(lang)
	yearResults, ok := c.Results[strconv.Itoa(year)]
	if !ok {
		return DayResult{}, false
	}
	langResults, ok := yearResults[lang]
	if !ok {
		return DayResult{}, false
	}
	result, ok := langResults[strconv.Itoa(day)]
	return result, ok
}

// Result returns one part's saved answer.
func (c Config) Result(year int, lang string, day, part int) (string, bool) {
	result, ok := c.dayResult(year, lang, day)
	if !ok {
		return "", false
	}
	if part == 1 {
		return result.Part1, result.Part1 != ""
	}
	if part == 2 {
		return result.Part2, result.Part2 != ""
	}
	return "", false
}

// Timing returns one part's saved runtime.
func (c Config) Timing(year int, lang string, day, part int) (time.Duration, bool) {
	result, ok := c.dayResult(year, lang, day)
	if !ok {
		return 0, false
	}
	var ns int64
	switch part {
	case 1:
		ns = result.Part1NS
	case 2:
		ns = result.Part2NS
	default:
		return 0, false
	}
	if ns <= 0 {
		return 0, false
	}
	return time.Duration(ns), true
}

// ParseTiming returns the saved parse step runtime.
func (c Config) ParseTiming(year int, lang string, day int) (time.Duration, bool) {
	result, ok := c.dayResult(year, lang, day)
	if !ok || result.ParseNS <= 0 {
		return 0, false
	}
	return time.Duration(result.ParseNS), true
}

func NormalizeLanguage(name string) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "go", "golang":
		return "go"
	case "gleam":
		return "gleam"
	case "js", "javascript", "node", "nodejs":
		return "js"
	case "cs", "csharp", "c#", "dotnet":
		return "cs"
	default:
		return strings.ToLower(strings.TrimSpace(name))
	}
}

func KnownLanguage(name string) bool {
	switch NormalizeLanguage(name) {
	case "go", "gleam", "js", "cs":
		return true
	default:
		return false
	}
}

func ValidateLanguage(name string) error {
	if !KnownLanguage(name) {
		return fmt.Errorf("unsupported language %q (expected go, gleam, js, or cs)", name)
	}
	return nil
}

func ResolveLanguages(cfg Config, requested []string) ([]string, error) {
	if len(requested) == 0 {
		if len(cfg.Languages) == 0 {
			return nil, errors.New("no languages initialized; run `advent init <go|gleam|js|cs>` first")
		}
		defaultLanguage := NormalizeLanguage(cfg.DefaultLanguage)
		if defaultLanguage == "" {
			defaultLanguage = cfg.Languages[0]
		}
		if err := ValidateLanguage(defaultLanguage); err != nil {
			return nil, fmt.Errorf("invalid default_language %q in %s", cfg.DefaultLanguage, FileName)
		}
		if !cfg.HasLanguage(defaultLanguage) {
			return nil, fmt.Errorf("default_language %q is not initialized in %s", defaultLanguage, FileName)
		}
		return []string{defaultLanguage}, nil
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
