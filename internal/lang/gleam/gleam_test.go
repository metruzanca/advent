package gleam

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/metruzanca/advent/internal/lang"
	"github.com/metruzanca/advent/internal/paths"
)

func TestInitAndScaffold(t *testing.T) {
	root := t.TempDir()
	a := New()
	if _, err := a.Init(context.Background(), root, ""); err != nil {
		t.Fatal(err)
	}
	p := paths.New(root)
	for _, path := range []string{p.GleamToml(), p.GleamSupportToml(), p.GleamRuntimeFile(), p.GleamRuntimeFFI(), p.SupportGitignore()} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("missing %s: %v", path, err)
		}
	}
	if _, err := os.Stat(filepath.Join(p.GleamSrcDir(), "advent_runtime.gleam")); !os.IsNotExist(err) {
		t.Fatal("visible runtime should not exist")
	}

	result, err := a.Scaffold(context.Background(), root, 2024, 1, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p.GleamDayFile(2024, 1)); err != nil {
		t.Fatal(err)
	}
	runner, err := os.ReadFile(p.GleamRunnerFile(2024, 1))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(runner), "import aoc_2024/day_01") {
		t.Fatalf("unexpected runner import:\n%s", runner)
	}
	if !strings.Contains(string(runner), "advent_runtime.run(day_01.part1, day_01.part2)") {
		t.Fatalf("unexpected runner:\n%s", runner)
	}
	supportToml, _ := os.ReadFile(p.GleamSupportToml())
	if !strings.Contains(string(supportToml), `advent = { path = "../../gleam" }`) {
		t.Fatalf("unexpected support gleam.toml:\n%s", supportToml)
	}
	if len(result.Created) == 0 {
		t.Fatal("expected created files")
	}
}

func TestParseDetection(t *testing.T) {
	root := t.TempDir()
	a := New()
	if _, err := a.Scaffold(context.Background(), root, 2024, 1, ""); err != nil {
		t.Fatal(err)
	}
	p := paths.New(root)
	daySource := `import gleam/int

pub fn parse(input: String) -> List(Int) { todo }

pub fn part1(input: List(Int)) -> Int { todo }
pub fn part2(input: List(Int)) -> Int { todo }
`
	if err := os.WriteFile(p.GleamDayFile(2024, 1), []byte(daySource), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Scaffold(context.Background(), root, 2024, 1, ""); err != nil {
		t.Fatal(err)
	}
	runner, _ := os.ReadFile(p.GleamRunnerFile(2024, 1))
	if !strings.Contains(string(runner), "advent_runtime.run_parsed(day_01.parse, day_01.part1, day_01.part2)") {
		t.Fatalf("unexpected runner:\n%s", runner)
	}
}

func TestOldLayoutDetected(t *testing.T) {
	root := t.TempDir()
	p := paths.New(root)
	if err := os.MkdirAll(p.GleamSrcDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p.GleamSrcDir(), "advent_runtime.gleam"), []byte("pub fn run() { Nil }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := New().Init(context.Background(), root, ""); !lang.IsOldLayout(err) {
		t.Fatalf("got %v, want old layout error", err)
	}
}

func TestRunIntegration(t *testing.T) {
	if os.Getenv("ADVENT_INTEGRATION") == "" {
		t.Skip("set ADVENT_INTEGRATION=1 to run Gleam integration tests")
	}
	if _, err := exec.LookPath("gleam"); err != nil {
		t.Skip("gleam is not installed")
	}
	root := t.TempDir()
	a := New()
	if _, err := a.Scaffold(context.Background(), root, 2024, 1, ""); err != nil {
		t.Fatal(err)
	}
	p := paths.New(root)
	daySource := `import gleam/int
import gleam/list
import gleam/string

pub fn parse(input: String) -> List(Int) {
  input
  |> string.trim()
  |> string.split("\n")
  |> list.map(fn(value) {
    let assert Ok(number) = int.parse(value)
    number
  })
}

pub fn part1(values: List(Int)) -> Int {
  list.fold(values, 0, fn(total, value) { total + value })
}

pub fn part2(values: List(Int)) -> Int {
  list.length(values)
}
`
	if err := os.WriteFile(p.GleamDayFile(2024, 1), []byte(daySource), 0o644); err != nil {
		t.Fatal(err)
	}
	prepared, err := a.Prepare(context.Background(), root, 2024, 1, "")
	if err != nil {
		t.Fatal(err)
	}
	defer prepared.Close()
	result, err := prepared.RunPart(context.Background(), 1, []byte("1\n2\n3\n"), lang.RunOptions{Runs: 3})
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(result.Stdout) != "6" {
		t.Fatalf("got %q", result.Stdout)
	}
	if result.Timing == nil || !result.Timing.HasParse {
		t.Fatalf("expected parse timing, got %+v", result.Timing)
	}
	if result.Timing.Runs != 3 {
		t.Fatalf("expected 3 runs, got %+v", result.Timing)
	}
	if result.Timing.Solve <= 0 {
		t.Fatalf("expected solve timing, got %+v", result.Timing)
	}
}
