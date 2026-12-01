package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"

	"github.com/metruzanca/advent/internal/fsutil"
)

const FileName = "advent.toml"

// DayResult holds the saved answers for one day. Results are shared by every
// language, so there is no language dimension here.
type DayResult struct {
	Part1    string `toml:"part1,omitempty"`
	Part2    string `toml:"part2,omitempty"`
	Example1 string `toml:"example1,omitempty"`
	Example2 string `toml:"example2,omitempty"`
}

// MarshalTOML keeps each day's result on one compact line, matching the
// gladvent style:
//
//	1 = { part1 = '123', part2 = '456', example1 = '6' }
func (d DayResult) MarshalTOML() ([]byte, error) {
	var parts []string
	for _, field := range []struct{ key, value string }{
		{"part1", d.Part1},
		{"part2", d.Part2},
		{"example1", d.Example1},
		{"example2", d.Example2},
	} {
		if err := appendString(&parts, field.key, field.value); err != nil {
			return nil, err
		}
	}
	return compactTable(parts), nil
}

// DayTiming holds the saved runtimes for one day of one language.
type DayTiming struct {
	ParseNS int64 `toml:"parse_ns,omitempty"`
	Part1NS int64 `toml:"part1_ns,omitempty"`
	Part2NS int64 `toml:"part2_ns,omitempty"`
}

// MarshalTOML keeps each day's timing on one compact line:
//
//	1 = { parse_ns = 1453, part1_ns = 170 }
func (d DayTiming) MarshalTOML() ([]byte, error) {
	var parts []string
	appendInt(&parts, "parse_ns", d.ParseNS)
	appendInt(&parts, "part1_ns", d.Part1NS)
	appendInt(&parts, "part2_ns", d.Part2NS)
	return compactTable(parts), nil
}

func appendString(parts *[]string, key, value string) error {
	if value == "" {
		return nil
	}
	quoted, err := tomlString(value)
	if err != nil {
		return err
	}
	*parts = append(*parts, key+" = "+quoted)
	return nil
}

func appendInt(parts *[]string, key string, value int64) {
	if value <= 0 {
		return
	}
	*parts = append(*parts, key+" = "+strconv.FormatInt(value, 10))
}

func compactTable(parts []string) []byte {
	if len(parts) == 0 {
		return []byte("{}")
	}
	return []byte("{ " + strings.Join(parts, ", ") + " }")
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

type ToolConfig struct {
	Cmd string `toml:"cmd,omitempty"`
}

type Config struct {
	Version         int      `toml:"version"`
	Languages       []string `toml:"languages"`
	DefaultLanguage string   `toml:"default_language,omitempty"`
	// Tools holds per-language executable choices, keyed by language and
	// encoded as [<language>] tables.
	Tools map[string]ToolConfig `toml:"-"`
	// Results is keyed by year, then day, and is shared by all languages.
	Results map[string]map[string]DayResult `toml:"-"`
	// Timings is keyed by year, language, then day.
	Timings map[string]map[string]map[string]DayTiming `toml:"-"`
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
	tools, err := parseTools(data)
	if err != nil {
		return Config{}, fmt.Errorf("parse %s: %w", FileName, err)
	}
	cfg.Tools = tools
	results, timings, err := parseSaved(data)
	if err != nil {
		return Config{}, fmt.Errorf("parse %s: %w", FileName, err)
	}
	cfg.Results = results
	cfg.Timings = timings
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

// parseTools reads the [<language>] tables, which map language names to an
// executable choice. Unknown top-level tables (such as results) are ignored.
func parseTools(data []byte) (map[string]ToolConfig, error) {
	var raw map[string]any
	if err := toml.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	tools := make(map[string]ToolConfig)
	for key, value := range raw {
		name := NormalizeLanguage(key)
		if !KnownLanguage(name) {
			continue
		}
		table, ok := value.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("[%s] must be a table with a cmd key", key)
		}
		rawCmd, ok := table["cmd"]
		if !ok {
			continue
		}
		command, ok := rawCmd.(string)
		if !ok || strings.TrimSpace(command) == "" {
			return nil, fmt.Errorf("[%s] cmd must be a non-empty string", key)
		}
		if _, exists := tools[name]; exists {
			return nil, fmt.Errorf("language %s is configured more than once; use a single [%s] table", name, name)
		}
		tools[name] = ToolConfig{Cmd: strings.TrimSpace(command)}
	}
	return tools, nil
}

// parseSaved reads the [results] and [timings] tables. Results used to be keyed
// by language, so an older [results.<year>.<lang>] table is migrated into the
// shared shape and its timing fields move to [timings.<year>.<lang>].
func parseSaved(data []byte) (map[string]map[string]DayResult, map[string]map[string]map[string]DayTiming, error) {
	var raw map[string]any
	if err := toml.Unmarshal(data, &raw); err != nil {
		return nil, nil, err
	}
	results := make(map[string]map[string]DayResult)
	timings := make(map[string]map[string]map[string]DayTiming)

	if rawResults, ok := raw["results"]; ok {
		years, ok := rawResults.(map[string]any)
		if !ok {
			return nil, nil, errors.New("[results] must be a table")
		}
		for _, year := range sortedMapKeys(years) {
			table, ok := years[year].(map[string]any)
			if !ok {
				return nil, nil, fmt.Errorf("[results.%s] must be a table", year)
			}
			for _, key := range sortedMapKeys(table) {
				value := table[key]
				if KnownLanguage(key) {
					days, ok := value.(map[string]any)
					if !ok {
						return nil, nil, fmt.Errorf("[results.%s.%s] must be a table", year, key)
					}
					lang := NormalizeLanguage(key)
					for _, day := range sortedMapKeys(days) {
						result, timing, err := decodeSavedDay(days[day])
						if err != nil {
							return nil, nil, fmt.Errorf("[results.%s.%s.%s]: %w", year, key, day, err)
						}
						mergeResult(results, year, day, result)
						setTiming(timings, year, lang, day, timing)
					}
					continue
				}
				result, _, err := decodeSavedDay(value)
				if err != nil {
					return nil, nil, fmt.Errorf("[results.%s.%s]: %w", year, key, err)
				}
				mergeResult(results, year, key, result)
			}
		}
	}

	if rawTimings, ok := raw["timings"]; ok {
		years, ok := rawTimings.(map[string]any)
		if !ok {
			return nil, nil, errors.New("[timings] must be a table")
		}
		for _, year := range sortedMapKeys(years) {
			langs, ok := years[year].(map[string]any)
			if !ok {
				return nil, nil, fmt.Errorf("[timings.%s] must be a table", year)
			}
			for _, lang := range sortedMapKeys(langs) {
				days, ok := langs[lang].(map[string]any)
				if !ok {
					return nil, nil, fmt.Errorf("[timings.%s.%s] must be a table", year, lang)
				}
				for _, day := range sortedMapKeys(days) {
					_, timing, err := decodeSavedDay(days[day])
					if err != nil {
						return nil, nil, fmt.Errorf("[timings.%s.%s.%s]: %w", year, lang, day, err)
					}
					setTiming(timings, year, NormalizeLanguage(lang), day, timing)
				}
			}
		}
	}
	return results, timings, nil
}

func decodeSavedDay(value any) (DayResult, DayTiming, error) {
	table, ok := value.(map[string]any)
	if !ok {
		return DayResult{}, DayTiming{}, errors.New("day entry must be a table")
	}
	var result DayResult
	var timing DayTiming
	for key, raw := range table {
		switch key {
		case "part1", "part2", "example1", "example2":
			text, err := savedString(key, raw)
			if err != nil {
				return DayResult{}, DayTiming{}, err
			}
			switch key {
			case "part1":
				result.Part1 = text
			case "part2":
				result.Part2 = text
			case "example1":
				result.Example1 = text
			case "example2":
				result.Example2 = text
			}
		case "parse_ns", "part1_ns", "part2_ns":
			number, err := savedInt(key, raw)
			if err != nil {
				return DayResult{}, DayTiming{}, err
			}
			switch key {
			case "parse_ns":
				timing.ParseNS = number
			case "part1_ns":
				timing.Part1NS = number
			case "part2_ns":
				timing.Part2NS = number
			}
		}
	}
	return result, timing, nil
}

func savedString(key string, value any) (string, error) {
	text, ok := value.(string)
	if !ok {
		return "", fmt.Errorf("%s must be a string", key)
	}
	return text, nil
}

func savedInt(key string, value any) (int64, error) {
	switch number := value.(type) {
	case int64:
		return number, nil
	case int:
		return int64(number), nil
	default:
		return 0, fmt.Errorf("%s must be an integer", key)
	}
}

func mergeResult(results map[string]map[string]DayResult, year, day string, add DayResult) {
	if add == (DayResult{}) {
		return
	}
	if results[year] == nil {
		results[year] = make(map[string]DayResult)
	}
	existing, ok := results[year][day]
	if !ok {
		results[year][day] = add
		return
	}
	if existing.Part1 == "" {
		existing.Part1 = add.Part1
	}
	if existing.Part2 == "" {
		existing.Part2 = add.Part2
	}
	if existing.Example1 == "" {
		existing.Example1 = add.Example1
	}
	if existing.Example2 == "" {
		existing.Example2 = add.Example2
	}
	results[year][day] = existing
}

func setTiming(timings map[string]map[string]map[string]DayTiming, year, lang, day string, timing DayTiming) {
	if timing == (DayTiming{}) {
		return
	}
	if timings[year] == nil {
		timings[year] = make(map[string]map[string]DayTiming)
	}
	if timings[year][lang] == nil {
		timings[year][lang] = make(map[string]DayTiming)
	}
	timings[year][lang][day] = timing
}

func Save(root string, cfg Config) error {
	if cfg.Version == 0 {
		cfg.Version = 1
	}
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "version = %d\n", cfg.Version)
	if len(cfg.Languages) > 0 {
		encoded, err := toml.Marshal(map[string][]string{"languages": cfg.Languages})
		if err != nil {
			return err
		}
		buf.Write(encoded)
	}
	if cfg.DefaultLanguage != "" {
		quoted, err := tomlString(cfg.DefaultLanguage)
		if err != nil {
			return err
		}
		fmt.Fprintf(&buf, "default_language = %s\n", quoted)
	}
	if len(cfg.Tools) > 0 {
		encoded, err := toml.Marshal(cfg.Tools)
		if err != nil {
			return err
		}
		buf.WriteString("\n")
		buf.Write(encoded)
	}
	if len(cfg.Results) > 0 {
		buf.WriteString("\n")
		if err := writeResults(&buf, cfg.Results); err != nil {
			return err
		}
	}
	if len(cfg.Timings) > 0 {
		if len(cfg.Results) == 0 {
			buf.WriteString("\n")
		}
		if err := writeTimings(&buf, cfg.Timings); err != nil {
			return err
		}
	}
	data := bytes.TrimRight(buf.Bytes(), "\n")
	data = append(data, '\n')
	return fsutil.WriteAtomic(filepath.Join(root, FileName), data, 0o644)
}

func writeResults(buf *bytes.Buffer, results map[string]map[string]DayResult) error {
	for _, year := range sortedMapKeys(results) {
		fmt.Fprintf(buf, "[results.%s]\n", year)
		days := results[year]
		for _, day := range sortedMapKeys(days) {
			encoded, err := days[day].MarshalTOML()
			if err != nil {
				return err
			}
			fmt.Fprintf(buf, "%s = %s\n", day, encoded)
		}
		buf.WriteString("\n")
	}
	return nil
}

func writeTimings(buf *bytes.Buffer, timings map[string]map[string]map[string]DayTiming) error {
	for _, year := range sortedMapKeys(timings) {
		for _, lang := range sortedMapKeys(timings[year]) {
			fmt.Fprintf(buf, "[timings.%s.%s]\n", year, lang)
			days := timings[year][lang]
			for _, day := range sortedMapKeys(days) {
				encoded, err := days[day].MarshalTOML()
				if err != nil {
					return err
				}
				fmt.Fprintf(buf, "%s = %s\n", day, encoded)
			}
			buf.WriteString("\n")
		}
	}
	return nil
}

func sortedMapKeys[V any](table map[string]V) []string {
	keys := make([]string, 0, len(table))
	for key := range table {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// Command returns the configured executable for a language, or an empty
// string when advent.toml has no [<language>] cmd.
func (c Config) Command(name string) string {
	return c.Tools[NormalizeLanguage(name)].Cmd
}

// SetCommand stores a language's executable choice. An empty command removes
// the setting.
func (c *Config) SetCommand(name, command string) {
	name = NormalizeLanguage(name)
	command = strings.TrimSpace(command)
	if command == "" {
		delete(c.Tools, name)
		return
	}
	if c.Tools == nil {
		c.Tools = make(map[string]ToolConfig)
	}
	c.Tools[name] = ToolConfig{Cmd: command}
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

func (c *Config) updateResult(year, day int, update func(*DayResult)) {
	if c.Results == nil {
		c.Results = make(map[string]map[string]DayResult)
	}
	yearKey := strconv.Itoa(year)
	if c.Results[yearKey] == nil {
		c.Results[yearKey] = make(map[string]DayResult)
	}
	dayKey := strconv.Itoa(day)
	result := c.Results[yearKey][dayKey]
	update(&result)
	c.Results[yearKey][dayKey] = result
}

func (c *Config) updateTiming(year int, lang string, day int, update func(*DayTiming)) {
	lang = NormalizeLanguage(lang)
	if c.Timings == nil {
		c.Timings = make(map[string]map[string]map[string]DayTiming)
	}
	yearKey := strconv.Itoa(year)
	if c.Timings[yearKey] == nil {
		c.Timings[yearKey] = make(map[string]map[string]DayTiming)
	}
	if c.Timings[yearKey][lang] == nil {
		c.Timings[yearKey][lang] = make(map[string]DayTiming)
	}
	dayKey := strconv.Itoa(day)
	timing := c.Timings[yearKey][lang][dayKey]
	update(&timing)
	if timing == (DayTiming{}) {
		delete(c.Timings[yearKey][lang], dayKey)
		if len(c.Timings[yearKey][lang]) == 0 {
			delete(c.Timings[yearKey], lang)
		}
		if len(c.Timings[yearKey]) == 0 {
			delete(c.Timings, yearKey)
		}
		return
	}
	c.Timings[yearKey][lang][dayKey] = timing
}

// SetResult stores one part's answer for a year and day. Results are shared by
// all languages.
func (c *Config) SetResult(year, day, part int, answer string) {
	if part != 1 && part != 2 {
		return
	}
	c.updateResult(year, day, func(result *DayResult) {
		if part == 1 {
			result.Part1 = answer
		} else {
			result.Part2 = answer
		}
	})
}

// SetExampleResult stores one part's example answer for a year and day.
func (c *Config) SetExampleResult(year, day, part int, answer string) {
	if part != 1 && part != 2 {
		return
	}
	c.updateResult(year, day, func(result *DayResult) {
		if part == 1 {
			result.Example1 = answer
		} else {
			result.Example2 = answer
		}
	})
}

// SetTiming stores one part's runtime for a language.
func (c *Config) SetTiming(year int, lang string, day, part int, duration time.Duration) {
	if part != 1 && part != 2 {
		return
	}
	c.updateTiming(year, lang, day, func(timing *DayTiming) {
		if part == 1 {
			timing.Part1NS = duration.Nanoseconds()
		} else {
			timing.Part2NS = duration.Nanoseconds()
		}
	})
}

// SetParseTiming stores the parse step runtime for a language. A zero duration
// clears it.
func (c *Config) SetParseTiming(year int, lang string, day int, duration time.Duration) {
	c.updateTiming(year, lang, day, func(timing *DayTiming) {
		timing.ParseNS = duration.Nanoseconds()
	})
}

func (c Config) dayResult(year, day int) (DayResult, bool) {
	yearResults, ok := c.Results[strconv.Itoa(year)]
	if !ok {
		return DayResult{}, false
	}
	result, ok := yearResults[strconv.Itoa(day)]
	return result, ok
}

func partAnswer(result DayResult, part int) (string, bool) {
	switch part {
	case 1:
		return result.Part1, result.Part1 != ""
	case 2:
		return result.Part2, result.Part2 != ""
	default:
		return "", false
	}
}

func exampleAnswer(result DayResult, part int) (string, bool) {
	switch part {
	case 1:
		return result.Example1, result.Example1 != ""
	case 2:
		return result.Example2, result.Example2 != ""
	default:
		return "", false
	}
}

// Result returns one part's saved answer.
func (c Config) Result(year, day, part int) (string, bool) {
	result, ok := c.dayResult(year, day)
	if !ok {
		return "", false
	}
	return partAnswer(result, part)
}

// ExampleResult returns one part's saved example answer.
func (c Config) ExampleResult(year, day, part int) (string, bool) {
	result, ok := c.dayResult(year, day)
	if !ok {
		return "", false
	}
	return exampleAnswer(result, part)
}

func (c Config) dayTiming(year int, lang string, day int) (DayTiming, bool) {
	lang = NormalizeLanguage(lang)
	yearTimings, ok := c.Timings[strconv.Itoa(year)]
	if !ok {
		return DayTiming{}, false
	}
	langTimings, ok := yearTimings[lang]
	if !ok {
		return DayTiming{}, false
	}
	timing, ok := langTimings[strconv.Itoa(day)]
	return timing, ok
}

// Timing returns one part's saved runtime for a language.
func (c Config) Timing(year int, lang string, day, part int) (time.Duration, bool) {
	timing, ok := c.dayTiming(year, lang, day)
	if !ok {
		return 0, false
	}
	var ns int64
	switch part {
	case 1:
		ns = timing.Part1NS
	case 2:
		ns = timing.Part2NS
	default:
		return 0, false
	}
	if ns <= 0 {
		return 0, false
	}
	return time.Duration(ns), true
}

// ParseTiming returns the saved parse step runtime for a language.
func (c Config) ParseTiming(year int, lang string, day int) (time.Duration, bool) {
	timing, ok := c.dayTiming(year, lang, day)
	if !ok || timing.ParseNS <= 0 {
		return 0, false
	}
	return time.Duration(timing.ParseNS), true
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
	case "python", "py":
		return "python"
	default:
		return strings.ToLower(strings.TrimSpace(name))
	}
}

func KnownLanguage(name string) bool {
	switch NormalizeLanguage(name) {
	case "go", "gleam", "js", "cs", "python":
		return true
	default:
		return false
	}
}

func ValidateLanguage(name string) error {
	if !KnownLanguage(name) {
		return fmt.Errorf("unsupported language %q (expected go, gleam, js, cs, or python)", name)
	}
	return nil
}

func ResolveLanguages(cfg Config, requested []string) ([]string, error) {
	if len(requested) == 0 {
		if len(cfg.Languages) == 0 {
			return nil, errors.New("no languages initialized; run `advent init <go|gleam|js|cs|python>` first")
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
