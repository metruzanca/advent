package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAddLanguageIsIdempotent(t *testing.T) {
	cfg := New()
	if !cfg.AddLanguage("go") {
		t.Fatal("expected go to be added")
	}
	if cfg.AddLanguage("golang") {
		t.Fatal("expected golang to normalize and be skipped")
	}
	if !cfg.AddLanguage("javascript") {
		t.Fatal("expected javascript to be added as js")
	}
	if len(cfg.Languages) != 2 || cfg.Languages[0] != "go" || cfg.Languages[1] != "js" {
		t.Fatalf("unexpected languages: %v", cfg.Languages)
	}
	if cfg.DefaultLanguage != "go" {
		t.Fatalf("unexpected default language: %q", cfg.DefaultLanguage)
	}
}

func TestCSharpAliases(t *testing.T) {
	for _, name := range []string{"cs", "csharp", "C#", "dotnet"} {
		if got := NormalizeLanguage(name); got != "cs" {
			t.Fatalf("NormalizeLanguage(%q) = %q, want cs", name, got)
		}
		if !KnownLanguage(name) {
			t.Fatalf("%q should be a known language", name)
		}
	}
}

func TestToolCommandsRoundTrip(t *testing.T) {
	root := t.TempDir()
	cfg := New()
	cfg.AddLanguage("js")
	cfg.AddLanguage("python")
	cfg.SetCommand("js", "bun")
	cfg.SetCommand("python", "python3.14")
	cfg.SetResult(2024, 1, 1, "6")
	if err := Save(root, cfg); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, FileName))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, want := range []string{"[js]", "[python]", "bun", "python3.14"} {
		if !strings.Contains(text, want) {
			t.Fatalf("expected %q in:\n%s", want, text)
		}
	}
	if strings.Index(text, "[js]") > strings.Index(text, "[results.") {
		t.Fatalf("tool tables should come before results:\n%s", text)
	}

	loaded, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if got := loaded.Command("js"); got != "bun" {
		t.Fatalf("js command: got %q, want bun", got)
	}
	if got := loaded.Command("python"); got != "python3.14" {
		t.Fatalf("python command: got %q, want python3.14", got)
	}
	if got := loaded.Command("go"); got != "" {
		t.Fatalf("go command: got %q, want empty", got)
	}
}

func TestToolCommandAliasTable(t *testing.T) {
	root := t.TempDir()
	data := "version = 1\nlanguages = ['js']\n\n[javascript]\ncmd = 'deno'\n"
	if err := os.WriteFile(filepath.Join(root, FileName), []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if got := loaded.Command("js"); got != "deno" {
		t.Fatalf("got %q, want deno", got)
	}
}

func TestToolCommandRejectsNonTable(t *testing.T) {
	root := t.TempDir()
	data := "version = 1\nlanguages = ['python']\npython = 'python3'\n"
	if err := os.WriteFile(filepath.Join(root, FileName), []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(root); err == nil || !strings.Contains(err.Error(), "must be a table") {
		t.Fatalf("got %v, want table error", err)
	}
}

func TestSetCommandWithEmptyValueRemovesTable(t *testing.T) {
	root := t.TempDir()
	cfg := New()
	cfg.AddLanguage("go")
	cfg.SetCommand("go", "go")
	cfg.SetCommand("go", "")
	if err := Save(root, cfg); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, FileName))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "[go]") {
		t.Fatalf("empty command should not be saved:\n%s", data)
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	root := t.TempDir()
	cfg := New()
	cfg.AddLanguage("go")
	cfg.AddLanguage("gleam")
	if err := Save(root, cfg); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Languages) != 2 || loaded.Version != 1 {
		t.Fatalf("unexpected config: %+v", loaded)
	}
	if loaded.DefaultLanguage != "go" {
		t.Fatalf("unexpected default language: %q", loaded.DefaultLanguage)
	}
}

func TestLoadMigratesMissingDefaultLanguage(t *testing.T) {
	root := t.TempDir()
	data := "version = 1\nlanguages = ['go', 'js']\n"
	if err := os.WriteFile(filepath.Join(root, FileName), []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.DefaultLanguage != "go" {
		t.Fatalf("got %q, want go", loaded.DefaultLanguage)
	}
}

func TestResultsRoundTrip(t *testing.T) {
	root := t.TempDir()
	cfg := New()
	cfg.AddLanguage("go")
	cfg.AddLanguage("js")
	cfg.SetResult(2024, 1, 1, "123")
	cfg.SetResult(2024, 1, 2, "456")
	cfg.SetResult(2024, 2, 1, "abc")
	if err := Save(root, cfg); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, FileName))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, want := range []string{
		"[results.2024]",
		"1 = { part1 = '123', part2 = '456' }",
		"2 = { part1 = 'abc' }",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("expected %q in:\n%s", want, text)
		}
	}
	if strings.Contains(text, "[results.2024.go]") {
		t.Fatalf("results should not be keyed by language:\n%s", text)
	}

	loaded, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := loaded.Result(2024, 1, 1); !ok || got != "123" {
		t.Fatalf("got %q, %v", got, ok)
	}
	if got, ok := loaded.Result(2024, 1, 2); !ok || got != "456" {
		t.Fatalf("got %q, %v", got, ok)
	}
	if got, ok := loaded.Result(2024, 2, 1); !ok || got != "abc" {
		t.Fatalf("got %q, %v", got, ok)
	}
	if _, ok := loaded.Result(2024, 2, 2); ok {
		t.Fatal("expected missing part 2")
	}
}

func TestExampleResultsRoundTrip(t *testing.T) {
	root := t.TempDir()
	cfg := New()
	cfg.SetResult(2024, 1, 1, "123")
	cfg.SetExampleResult(2024, 1, 1, "6")
	cfg.SetExampleResult(2024, 1, 2, "9")
	if err := Save(root, cfg); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, FileName))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if want := "1 = { part1 = '123', example1 = '6', example2 = '9' }"; !strings.Contains(text, want) {
		t.Fatalf("expected %q in:\n%s", want, text)
	}

	loaded, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := loaded.ExampleResult(2024, 1, 1); !ok || got != "6" {
		t.Fatalf("example 1: got %q, %v", got, ok)
	}
	if got, ok := loaded.ExampleResult(2024, 1, 2); !ok || got != "9" {
		t.Fatalf("example 2: got %q, %v", got, ok)
	}
	if got, ok := loaded.Result(2024, 1, 1); !ok || got != "123" {
		t.Fatalf("part 1: got %q, %v", got, ok)
	}
	if _, ok := loaded.Result(2024, 1, 2); ok {
		t.Fatal("example answers must not be saved as part answers")
	}
}

func TestTimingRoundTrip(t *testing.T) {
	root := t.TempDir()
	cfg := New()
	cfg.SetResult(2024, 1, 1, "6")
	cfg.SetResult(2024, 1, 2, "3")
	cfg.SetParseTiming(2024, "go", 1, 1453*time.Nanosecond)
	cfg.SetTiming(2024, "go", 1, 1, 170*time.Nanosecond)
	cfg.SetTiming(2024, "go", 1, 2, 100*time.Nanosecond)
	if err := Save(root, cfg); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, FileName))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, want := range []string{"[timings.2024.go]", "parse_ns = 1453", "part1_ns = 170", "part2_ns = 100"} {
		if !strings.Contains(text, want) {
			t.Fatalf("expected %q in:\n%s", want, text)
		}
	}
	if strings.Contains(text, "[results.2024.go]") {
		t.Fatalf("results should not be keyed by language:\n%s", text)
	}

	loaded, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := loaded.ParseTiming(2024, "go", 1); !ok || got != 1453*time.Nanosecond {
		t.Fatalf("parse timing: %v, %v", got, ok)
	}
	if got, ok := loaded.Timing(2024, "go", 1, 1); !ok || got != 170*time.Nanosecond {
		t.Fatalf("part 1 timing: %v, %v", got, ok)
	}
	if got, ok := loaded.Timing(2024, "go", 1, 2); !ok || got != 100*time.Nanosecond {
		t.Fatalf("part 2 timing: %v, %v", got, ok)
	}
	if _, ok := loaded.ParseTiming(2024, "js", 1); ok {
		t.Fatal("timings must stay per language")
	}
}

func TestResultEscaping(t *testing.T) {
	for _, value := range []string{"a\nb", "it's", `back\slash`, "quote\"inside"} {
		t.Run(value, func(t *testing.T) {
			root := t.TempDir()
			cfg := New()
			cfg.SetResult(2024, 1, 1, value)
			if err := Save(root, cfg); err != nil {
				t.Fatal(err)
			}
			loaded, err := Load(root)
			if err != nil {
				t.Fatal(err)
			}
			if got, ok := loaded.Result(2024, 1, 1); !ok || got != value {
				t.Fatalf("got %q, %v, want %q", got, ok, value)
			}
		})
	}
}

func TestFindRootWalksUp(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, FileName), []byte("version = 1\nlanguages = [\"go\"]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	found, ok := FindRoot(nested)
	if !ok {
		t.Fatal("expected to find the root")
	}
	if found != root {
		t.Fatalf("got %s, want %s", found, root)
	}
}

func TestResolveLanguages(t *testing.T) {
	cfg := New()
	cfg.AddLanguage("go")
	cfg.AddLanguage("js")

	defaultLangs, err := ResolveLanguages(cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(defaultLangs) != 1 || defaultLangs[0] != "go" {
		t.Fatalf("got %v", defaultLangs)
	}

	explicit, err := ResolveLanguages(cfg, []string{"go", "js"})
	if err != nil {
		t.Fatal(err)
	}
	if len(explicit) != 2 {
		t.Fatalf("got %v", explicit)
	}

	one, err := ResolveLanguages(cfg, []string{"js"})
	if err != nil {
		t.Fatal(err)
	}
	if len(one) != 1 || one[0] != "js" {
		t.Fatalf("got %v", one)
	}

	if _, err := ResolveLanguages(cfg, []string{"gleam"}); err == nil {
		t.Fatal("expected uninitialized language to fail")
	}
	if _, err := ResolveLanguages(cfg, []string{"cobol"}); err == nil {
		t.Fatal("expected unknown language to fail")
	}
}

func TestResolveRejectsInvalidDefaultLanguage(t *testing.T) {
	cfg := New()
	cfg.AddLanguage("go")
	cfg.DefaultLanguage = "js"
	if _, err := ResolveLanguages(cfg, nil); err == nil {
		t.Fatal("expected an uninitialized default language to fail")
	}

	cfg.DefaultLanguage = "cobol"
	if _, err := ResolveLanguages(cfg, nil); err == nil {
		t.Fatal("expected an unknown default language to fail")
	}
}

func TestLoadMigratesPerLanguageResults(t *testing.T) {
	root := t.TempDir()
	data := `version = 1
languages = ['go', 'js']

[results.2024.go]
1 = { part1 = '123', part2 = '456', parse_ns = 10, part1_ns = 20 }

[results.2024.javascript]
1 = { part1 = '123', part2 = '456' }
2 = { part1 = 'abc' }
`
	if err := os.WriteFile(filepath.Join(root, FileName), []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := loaded.Result(2024, 1, 1); !ok || got != "123" {
		t.Fatalf("part 1: got %q, %v", got, ok)
	}
	if got, ok := loaded.Result(2024, 1, 2); !ok || got != "456" {
		t.Fatalf("part 2: got %q, %v", got, ok)
	}
	if got, ok := loaded.Result(2024, 2, 1); !ok || got != "abc" {
		t.Fatalf("day 2: got %q, %v", got, ok)
	}
	if got, ok := loaded.Timing(2024, "go", 1, 1); !ok || got != 20*time.Nanosecond {
		t.Fatalf("go part 1 timing: %v, %v", got, ok)
	}
	if got, ok := loaded.ParseTiming(2024, "go", 1); !ok || got != 10*time.Nanosecond {
		t.Fatalf("go parse timing: %v, %v", got, ok)
	}
	if _, ok := loaded.Timing(2024, "js", 1, 1); ok {
		t.Fatal("js should not inherit go timings")
	}

	if err := Save(root, loaded); err != nil {
		t.Fatal(err)
	}
	text, err := os.ReadFile(filepath.Join(root, FileName))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"[results.2024]", "[timings.2024.go]", "1 = { part1 = '123', part2 = '456' }"} {
		if !strings.Contains(string(text), want) {
			t.Fatalf("expected %q in:\n%s", want, text)
		}
	}
	if strings.Contains(string(text), "[results.2024.go]") {
		t.Fatalf("old result table should be migrated:\n%s", text)
	}
}
