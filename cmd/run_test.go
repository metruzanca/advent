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
)

func TestSaveResultsOnlySavesCompleteLanguages(t *testing.T) {
	root := t.TempDir()
	cfg := config.New()
	cfg.AddLanguage("go")
	cfg.AddLanguage("js")
	target := day.Target{Year: 2024, Day: 1}
	report := runner.Report{Results: map[string]map[int]string{
		"go": {1: "11", 2: "22"},
		"js": {1: "11"},
	}}
	var out, errOut bytes.Buffer
	if err := saveResults(root, cfg, target, report, &out, &errOut); err != nil {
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
	if _, ok := loaded.Result(2024, "js", 1, 1); ok {
		t.Fatal("partial js result should not be saved")
	}
	if !strings.Contains(errOut.String(), "not saving js results") {
		t.Fatalf("unexpected stderr: %s", errOut.String())
	}
	if !strings.Contains(out.String(), "saved results to advent.toml") {
		t.Fatalf("unexpected stdout: %s", out.String())
	}
}

func TestSaveResultsWithNoCompleteResults(t *testing.T) {
	root := t.TempDir()
	cfg := config.New()
	cfg.AddLanguage("go")
	report := runner.Report{Results: map[string]map[int]string{"go": {1: "11"}}}
	var out, errOut bytes.Buffer
	if err := saveResults(root, cfg, day.Target{Year: 2024, Day: 1}, report, &out, &errOut); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, config.FileName)); !os.IsNotExist(err) {
		t.Fatalf("advent.toml should not be written, stat err = %v", err)
	}
	if !strings.Contains(errOut.String(), "no complete results to save") {
		t.Fatalf("unexpected stderr: %s", errOut.String())
	}
}
