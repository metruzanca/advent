package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/metruzanca/advent/internal/config"
	"github.com/metruzanca/advent/internal/day"
	"github.com/metruzanca/advent/internal/runner"
	"github.com/metruzanca/advent/internal/ui"
)

func TestSavedExpectations(t *testing.T) {
	cfg := config.New()
	cfg.SetResult(2024, "go", 1, 1, "11")
	cfg.SetResult(2024, "js", 1, 2, "22")

	got := savedExpectations(cfg, day.Target{Year: 2024, Day: 1}, []string{"go", "js", "gleam"})
	if got["go"][1] != "11" {
		t.Fatalf("go part 1: %+v", got)
	}
	if _, ok := got["go"][2]; ok {
		t.Fatalf("go part 2 should be absent: %+v", got)
	}
	if got["js"][2] != "22" {
		t.Fatalf("js part 2: %+v", got)
	}
	if _, ok := got["gleam"]; ok {
		t.Fatalf("gleam should be absent: %+v", got)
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
	if err := saveResults(root, cfg, target, report, u); err != nil {
		t.Fatal(err)
	}

	loaded, err := config.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	for part, want := range map[int]string{1: "11", 2: "22"} {
		got, ok := loaded.Result(2024, "go", 1, part)
		if !ok || got != want {
			t.Fatalf("go part %d: got %q, %v", part, got, ok)
		}
	}
	if got, ok := loaded.Result(2024, "js", 1, 1); !ok || got != "11" {
		t.Fatalf("js part 1: got %q, %v", got, ok)
	}
	if _, ok := loaded.Result(2024, "js", 1, 2); ok {
		t.Fatal("js part 2 should not be saved")
	}
	if got, ok := loaded.Result(2024, "gleam", 1, 2); !ok || got != "22" {
		t.Fatalf("gleam part 2: got %q, %v", got, ok)
	}
	if _, ok := loaded.Result(2024, "gleam", 1, 1); ok {
		t.Fatal("gleam part 1 should not be saved")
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
	cfg.SetResult(2024, "go", 1, 2, "old2")
	var out, errOut bytes.Buffer
	u := ui.New(&out, &errOut, ui.Never)
	report := runner.Report{Results: map[string]map[int]string{"go": {1: "new1"}}}
	if err := saveResults(root, cfg, day.Target{Year: 2024, Day: 1}, report, u); err != nil {
		t.Fatal(err)
	}

	loaded, err := config.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := loaded.Result(2024, "go", 1, 1); !ok || got != "new1" {
		t.Fatalf("part 1: got %q, %v", got, ok)
	}
	if got, ok := loaded.Result(2024, "go", 1, 2); !ok || got != "old2" {
		t.Fatalf("part 2 should be preserved: got %q, %v", got, ok)
	}
}

func TestSaveResultsWithNoSuccessfulParts(t *testing.T) {
	root := t.TempDir()
	cfg := config.New()
	cfg.AddLanguage("go")
	report := runner.Report{Results: map[string]map[int]string{}}
	var out, errOut bytes.Buffer
	u := ui.New(&out, &errOut, ui.Never)
	if err := saveResults(root, cfg, day.Target{Year: 2024, Day: 1}, report, u); err != nil {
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

func TestSaveResultsAlwaysUsesANSI(t *testing.T) {
	root := t.TempDir()
	cfg := config.New()
	cfg.AddLanguage("go")
	report := runner.Report{Results: map[string]map[int]string{"go": {1: "11"}}}
	var out, errOut bytes.Buffer
	u := ui.New(&out, &errOut, ui.Always)
	if err := saveResults(root, cfg, day.Target{Year: 2024, Day: 1}, report, u); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "\x1b[") {
		t.Fatalf("expected ANSI output, got %q", out.String())
	}
}
