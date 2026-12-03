package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/metruzanca/advent/internal/config"
	"github.com/metruzanca/advent/internal/day"
	"github.com/metruzanca/advent/internal/lang"
	"github.com/metruzanca/advent/internal/paths"
	"github.com/metruzanca/advent/internal/runner"
	"github.com/metruzanca/advent/internal/ui"
)

func TestSavedExpectations(t *testing.T) {
	cfg := config.New()
	cfg.SetResult(2024, 1, 1, "11")
	cfg.SetResult(2024, 2, 1, "22")

	got := savedExpectations(cfg, day.Target{Year: 2024, Day: 1}, []string{"go", "js", "gleam"})
	for _, lang := range []string{"go", "js", "gleam"} {
		if got[lang][1] != "11" {
			t.Fatalf("%s part 1: %+v", lang, got)
		}
		if _, ok := got[lang][2]; ok {
			t.Fatalf("%s part 2 should be absent: %+v", lang, got)
		}
	}
}

func TestSavedTimingExpectations(t *testing.T) {
	cfg := config.New()
	cfg.SetTiming(2024, "go", 1, 1, 10*time.Millisecond)
	cfg.SetTiming(2024, "go", 1, 2, 20*time.Millisecond)
	cfg.SetParseTiming(2024, "go", 1, 5*time.Millisecond)
	cfg.SetTiming(2024, "js", 1, 1, 7*time.Millisecond)

	got := savedTimingExpectations(cfg, day.Target{Year: 2024, Day: 1}, []string{"go", "js", "gleam"})
	if !got["go"].HasParse || got["go"].Parse != 5*time.Millisecond {
		t.Fatalf("go parse: %+v", got)
	}
	if got["go"].Parts[1] != 10*time.Millisecond || got["go"].Parts[2] != 20*time.Millisecond {
		t.Fatalf("go parts: %+v", got)
	}
	if got["js"].Parts[1] != 7*time.Millisecond {
		t.Fatalf("js parts: %+v", got)
	}
	if _, ok := got["gleam"]; ok {
		t.Fatalf("gleam should be absent: %+v", got)
	}
}

func TestSaveResultsWithTimings(t *testing.T) {
	root := t.TempDir()
	cfg := config.New()
	cfg.AddLanguage("go")
	report := runner.Report{
		Results: map[string]map[int]string{"go": {1: "11", 2: "22"}},
		Timings: map[string]map[int]*lang.Timing{
			"go": {
				1: {Parse: 5 * time.Millisecond, Solve: 10 * time.Millisecond, HasParse: true},
				2: {Parse: 6 * time.Millisecond, Solve: 20 * time.Millisecond, HasParse: true},
			},
		},
	}
	var out, errOut bytes.Buffer
	u := ui.New(&out, &errOut, ui.Never)
	if err := saveResults(root, cfg, day.Target{Year: 2024, Day: 1}, report, u, true); err != nil {
		t.Fatal(err)
	}

	loaded, err := config.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := loaded.ParseTiming(2024, "go", 1); !ok || got != 5*time.Millisecond {
		t.Fatalf("parse timing: %v, %v", got, ok)
	}
	if got, ok := loaded.Timing(2024, "go", 1, 1); !ok || got != 10*time.Millisecond {
		t.Fatalf("part 1 timing: %v, %v", got, ok)
	}
	if got, ok := loaded.Timing(2024, "go", 1, 2); !ok || got != 20*time.Millisecond {
		t.Fatalf("part 2 timing: %v, %v", got, ok)
	}
	if !strings.Contains(out.String(), "+ timings") {
		t.Fatalf("unexpected stdout: %s", out.String())
	}
}

func TestSaveResultsWithoutTimePreservesTimings(t *testing.T) {
	root := t.TempDir()
	cfg := config.New()
	cfg.AddLanguage("go")
	cfg.SetTiming(2024, "go", 1, 1, 10*time.Millisecond)
	report := runner.Report{
		Results: map[string]map[int]string{"go": {1: "11"}},
		Timings: map[string]map[int]*lang.Timing{
			"go": {1: {Solve: 20 * time.Millisecond}},
		},
	}
	var out, errOut bytes.Buffer
	u := ui.New(&out, &errOut, ui.Never)
	if err := saveResults(root, cfg, day.Target{Year: 2024, Day: 1}, report, u, false); err != nil {
		t.Fatal(err)
	}

	loaded, err := config.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := loaded.Timing(2024, "go", 1, 1); !ok || got != 10*time.Millisecond {
		t.Fatalf("timing should be preserved: %v, %v", got, ok)
	}
}

func TestSaveResultsClearsParseTimingWhenParseIsGone(t *testing.T) {
	root := t.TempDir()
	cfg := config.New()
	cfg.AddLanguage("go")
	cfg.SetParseTiming(2024, "go", 1, 10*time.Millisecond)
	report := runner.Report{
		Results: map[string]map[int]string{"go": {1: "11"}},
		Timings: map[string]map[int]*lang.Timing{
			"go": {1: {Solve: 20 * time.Millisecond}},
		},
	}
	var out, errOut bytes.Buffer
	u := ui.New(&out, &errOut, ui.Never)
	if err := saveResults(root, cfg, day.Target{Year: 2024, Day: 1}, report, u, true); err != nil {
		t.Fatal(err)
	}

	loaded, err := config.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := loaded.ParseTiming(2024, "go", 1); ok {
		t.Fatalf("parse timing should be cleared, got %v", got)
	}
}

func TestSaveResultsSavesSuccessfulParts(t *testing.T) {
	root := t.TempDir()
	cfg := config.New()
	cfg.AddLanguage("go")
	cfg.AddLanguage("js")
	cfg.AddLanguage("gleam")
	target := day.Target{Year: 2024, Day: 1}
	report := runner.Report{Results: map[string]map[int]string{
		"go":    {1: "11", 2: "22"},
		"js":    {1: "11"},
		"gleam": {2: "22"},
	}}
	var out, errOut bytes.Buffer
	u := ui.New(&out, &errOut, ui.Never)
	if err := saveResults(root, cfg, target, report, u, false); err != nil {
		t.Fatal(err)
	}

	loaded, err := config.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	for part, want := range map[int]string{1: "11", 2: "22"} {
		got, ok := loaded.Result(2024, 1, part)
		if !ok || got != want {
			t.Fatalf("part %d: got %q, %v", part, got, ok)
		}
	}
	if strings.Contains(errOut.String(), "both parts must succeed") {
		t.Fatalf("unexpected warning: %s", errOut.String())
	}
	if !strings.Contains(out.String(), "js") || !strings.Contains(out.String(), "saved    part 1") {
		t.Fatalf("unexpected stdout: %s", out.String())
	}
	if !strings.Contains(out.String(), "gleam") || !strings.Contains(out.String(), "saved    part 2") {
		t.Fatalf("unexpected stdout: %s", out.String())
	}
	if !strings.Contains(out.String(), "saved results to advent.toml") {
		t.Fatalf("unexpected stdout: %s", out.String())
	}
}

func TestSaveResultsPreservesPreviouslySavedPart(t *testing.T) {
	root := t.TempDir()
	cfg := config.New()
	cfg.AddLanguage("go")
	cfg.SetResult(2024, 1, 2, "old2")
	var out, errOut bytes.Buffer
	u := ui.New(&out, &errOut, ui.Never)
	report := runner.Report{Results: map[string]map[int]string{"go": {1: "new1"}}}
	if err := saveResults(root, cfg, day.Target{Year: 2024, Day: 1}, report, u, false); err != nil {
		t.Fatal(err)
	}

	loaded, err := config.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := loaded.Result(2024, 1, 1); !ok || got != "new1" {
		t.Fatalf("part 1: got %q, %v", got, ok)
	}
	if got, ok := loaded.Result(2024, 1, 2); !ok || got != "old2" {
		t.Fatalf("part 2 should be preserved: got %q, %v", got, ok)
	}
}

func TestSaveExampleResultsWritesExamplesTOML(t *testing.T) {
	root := t.TempDir()
	p := paths.New(root)
	if err := os.MkdirAll(p.YearInputsDir(2024), 0o755); err != nil {
		t.Fatal(err)
	}
	body := `[part1]
examples = [
  "one",
  """
multi
line
""",
]
answers = ["", ""]

[part2]
examples = ["two"]
answers = [""]
`
	if err := os.WriteFile(p.ExamplesFile(2024, 1), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	report := runner.Report{
		Examples: []runner.ExampleReport{
			{Part: 1, Index: 1, Label: "01.examples.toml part 1 #1", Results: map[string]map[int]string{"go": {1: "6"}}},
			{Part: 1, Index: 2, Label: "01.examples.toml part 1 #2", Results: map[string]map[int]string{"go": {1: "9"}}},
			{Part: 2, Index: 1, Label: "01.examples.toml part 2 #1", Results: map[string]map[int]string{"go": {2: "10"}}},
		},
	}
	var out, errOut bytes.Buffer
	u := ui.New(&out, &errOut, ui.Never)
	if err := saveExampleResults(root, day.Target{Year: 2024, Day: 1}, report, u); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(p.ExamplesFile(2024, 1))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, want := range []string{
		"'''\nmulti\nline\n'''",
		"answers = [\n  '6',\n  '9',\n]",
		"answers = [\n  '10',\n]",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("expected %q in:\n%s", want, text)
		}
	}
	if _, err := os.Stat(filepath.Join(root, config.FileName)); !os.IsNotExist(err) {
		t.Fatalf("advent.toml should not be written, stat err = %v", err)
	}
	if !strings.Contains(out.String(), "saved example answers to") {
		t.Fatalf("unexpected stdout: %s", out.String())
	}
}

func TestSaveResultsWithNoSuccessfulParts(t *testing.T) {
	root := t.TempDir()
	cfg := config.New()
	cfg.AddLanguage("go")
	report := runner.Report{Results: map[string]map[int]string{}}
	var out, errOut bytes.Buffer
	u := ui.New(&out, &errOut, ui.Never)
	if err := saveResults(root, cfg, day.Target{Year: 2024, Day: 1}, report, u, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, config.FileName)); !os.IsNotExist(err) {
		t.Fatalf("advent.toml should not be written, stat err = %v", err)
	}
	if !strings.Contains(errOut.String(), "no results to save") {
		t.Fatalf("unexpected stderr: %s", errOut.String())
	}
	if strings.Contains(out.String(), "saved results") {
		t.Fatalf("unexpected stdout: %s", out.String())
	}
}

func TestSaveResultsSkipsTodoParts(t *testing.T) {
	root := t.TempDir()
	cfg := config.New()
	cfg.AddLanguage("go")
	report := runner.Report{
		Results: map[string]map[int]string{"go": {1: "11"}},
		Todos:   map[string]map[int]bool{"go": {2: true}},
	}
	var out, errOut bytes.Buffer
	u := ui.New(&out, &errOut, ui.Never)
	if err := saveResults(root, cfg, day.Target{Year: 2024, Day: 1}, report, u, false); err != nil {
		t.Fatal(err)
	}

	loaded, err := config.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := loaded.Result(2024, 1, 1); !ok || got != "11" {
		t.Fatalf("part 1: got %q, %v", got, ok)
	}
	if _, ok := loaded.Result(2024, 1, 2); ok {
		t.Fatal("a todo part must not be saved")
	}
	if !strings.Contains(out.String(), "todo") || !strings.Contains(out.String(), "part 2 (not saved)") {
		t.Fatalf("unexpected stdout: %s", out.String())
	}
	if strings.Contains(errOut.String(), "no results to save") {
		t.Fatalf("unexpected warning: %s", errOut.String())
	}
}

func TestSaveResultsWithOnlyTodos(t *testing.T) {
	root := t.TempDir()
	cfg := config.New()
	cfg.AddLanguage("go")
	report := runner.Report{Todos: map[string]map[int]bool{"go": {1: true, 2: true}}}
	var out, errOut bytes.Buffer
	u := ui.New(&out, &errOut, ui.Never)
	if err := saveResults(root, cfg, day.Target{Year: 2024, Day: 1}, report, u, false); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(root, config.FileName)); !os.IsNotExist(err) {
		t.Fatalf("advent.toml should not be written, stat err = %v", err)
	}
	if !strings.Contains(out.String(), "todo") || !strings.Contains(out.String(), "nothing to save yet") {
		t.Fatalf("unexpected stdout: %s", out.String())
	}
	if strings.Contains(errOut.String(), "no results to save") {
		t.Fatalf("unexpected warning: %s", errOut.String())
	}
}

func TestSaveExampleResultsSkipsTodos(t *testing.T) {
	root := t.TempDir()
	report := runner.Report{Examples: []runner.ExampleReport{{
		Part:  1,
		Index: 0,
		Label: "example 1",
		Todos: map[string]map[int]bool{"go": {1: true}},
	}}}
	var out, errOut bytes.Buffer
	u := ui.New(&out, &errOut, ui.Never)
	if err := saveExampleResults(root, day.Target{Year: 2024, Day: 1}, report, u); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(out.String(), "todo") || !strings.Contains(out.String(), "example 1 (not saved)") {
		t.Fatalf("unexpected stdout: %s", out.String())
	}
	if !strings.Contains(out.String(), "nothing to save yet") {
		t.Fatalf("unexpected stdout: %s", out.String())
	}
	if strings.Contains(errOut.String(), "no results to save") {
		t.Fatalf("unexpected warning: %s", errOut.String())
	}
}

func TestSaveResultsAlwaysUsesANSI(t *testing.T) {
	root := t.TempDir()
	cfg := config.New()
	cfg.AddLanguage("go")
	report := runner.Report{Results: map[string]map[int]string{"go": {1: "11"}}}
	var out, errOut bytes.Buffer
	u := ui.New(&out, &errOut, ui.Always)
	if err := saveResults(root, cfg, day.Target{Year: 2024, Day: 1}, report, u, false); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "\x1b[") {
		t.Fatalf("expected ANSI output, got %q", out.String())
	}
}
