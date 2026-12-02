package golang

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
	for _, path := range []string{p.GoModFile(), p.GoSupportModFile(), p.GoRuntimeFile(), p.SupportGitignore()} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("missing %s: %v", path, err)
		}
	}
	if _, err := os.Stat(filepath.Join(p.Go, "internal", "aocrun")); !os.IsNotExist(err) {
		t.Fatalf("visible runtime should not exist")
	}

	if _, err := a.Scaffold(context.Background(), root, 2024, 1, ""); err != nil {
		t.Fatal(err)
	}
	solution, err := os.ReadFile(p.GoSolutionFile(2024, 1))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(solution), "package day01") {
		t.Fatalf("unexpected solution:\n%s", solution)
	}
	if _, err := os.Stat(filepath.Join(p.GoDayDir(2024, 1), "main.go")); !os.IsNotExist(err) {
		t.Fatalf("visible main.go should not exist")
	}
	main, err := os.ReadFile(p.GoMainFile(2024, 1))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(main), "aocrun.MainNoParse(day.Part1, day.Part2)") {
		t.Fatalf("unexpected main:\n%s", main)
	}
	hiddenMod, _ := os.ReadFile(p.GoSupportModFile())
	if !strings.Contains(string(hiddenMod), "replace advent => ../../go") {
		t.Fatalf("unexpected hidden go.mod:\n%s", hiddenMod)
	}
}

func TestParseDetection(t *testing.T) {
	root := t.TempDir()
	a := New()
	if _, err := a.Scaffold(context.Background(), root, 2024, 1, ""); err != nil {
		t.Fatal(err)
	}
	p := paths.New(root)
	solution := `package day01

import "strings"

func Parse(input string) []string {
	return strings.Fields(input)
}

func Part1(input []string) int { return len(input) }
func Part2(input []string) int { return len(input) }
`
	if err := os.WriteFile(p.GoSolutionFile(2024, 1), []byte(solution), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Scaffold(context.Background(), root, 2024, 1, ""); err != nil {
		t.Fatal(err)
	}
	main, _ := os.ReadFile(p.GoMainFile(2024, 1))
	if !strings.Contains(string(main), "aocrun.Main(day.Parse, day.Part1, day.Part2)") {
		t.Fatalf("unexpected main:\n%s", main)
	}

	solution = `package day01

func Parse(input string) ([]int, error) { return []int{1}, nil }
func Part1(input []int) int { return len(input) }
func Part2(input []int) int { return len(input) }
`
	if err := os.WriteFile(p.GoSolutionFile(2024, 1), []byte(solution), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Scaffold(context.Background(), root, 2024, 1, ""); err != nil {
		t.Fatal(err)
	}
	main, _ = os.ReadFile(p.GoMainFile(2024, 1))
	if !strings.Contains(string(main), "aocrun.MainErr(day.Parse, day.Part1, day.Part2)") {
		t.Fatalf("unexpected main:\n%s", main)
	}
}

func TestParseInTestFileIsIgnored(t *testing.T) {
	root := t.TempDir()
	a := New()
	if _, err := a.Scaffold(context.Background(), root, 2024, 1, ""); err != nil {
		t.Fatal(err)
	}
	p := paths.New(root)
	testFile := filepath.Join(p.GoDayDir(2024, 1), "solution_test.go")
	if err := os.WriteFile(testFile, []byte("package day01\n\nfunc Parse(input string) []string { return nil }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Scaffold(context.Background(), root, 2024, 1, ""); err != nil {
		t.Fatal(err)
	}
	main, _ := os.ReadFile(p.GoMainFile(2024, 1))
	if !strings.Contains(string(main), "aocrun.MainNoParse(day.Part1, day.Part2)") {
		t.Fatalf("unexpected main:\n%s", main)
	}
}

func TestInvalidParseSignature(t *testing.T) {
	root := t.TempDir()
	a := New()
	if _, err := a.Scaffold(context.Background(), root, 2024, 1, ""); err != nil {
		t.Fatal(err)
	}
	p := paths.New(root)
	solution := `package day01

func Parse(input int) []int { return nil }
func Part1(input []int) int { return len(input) }
func Part2(input []int) int { return len(input) }
`
	if err := os.WriteFile(p.GoSolutionFile(2024, 1), []byte(solution), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Scaffold(context.Background(), root, 2024, 1, ""); err == nil {
		t.Fatal("expected an invalid Parse signature to fail")
	}
}

func TestRunIntegration(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not installed")
	}
	root := t.TempDir()
	a := New()
	if _, err := a.Scaffold(context.Background(), root, 2024, 1, ""); err != nil {
		t.Fatal(err)
	}
	p := paths.New(root)
	solution := `package day01

import (
	"strconv"
	"strings"
)

func Parse(input string) ([]int, error) {
	var out []int
	for _, field := range strings.Fields(input) {
		value, err := strconv.Atoi(field)
		if err != nil {
			return nil, err
		}
		out = append(out, value)
	}
	return out, nil
}

func Part1(values []int) int {
	total := 0
	for _, value := range values {
		total += value
	}
	return total
}

func Part2(values []int) int { return len(values) }
`
	if err := os.WriteFile(p.GoSolutionFile(2024, 1), []byte(solution), 0o644); err != nil {
		t.Fatal(err)
	}
	prepared, err := a.Prepare(context.Background(), root, 2024, 1, "")
	if err != nil {
		t.Fatal(err)
	}
	defer prepared.Close()

	result, err := prepared.RunPart(context.Background(), 1, []byte("1 2 3\n"), lang.RunOptions{Runs: 3})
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
	result, err = prepared.RunPart(context.Background(), 2, []byte("1 2 3\n"), lang.RunOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(result.Stdout) != "3" {
		t.Fatalf("got %q", result.Stdout)
	}
}

func TestRunIntegrationWithParseValue(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not installed")
	}
	root := t.TempDir()
	a := New()
	if _, err := a.Scaffold(context.Background(), root, 2024, 1, ""); err != nil {
		t.Fatal(err)
	}
	p := paths.New(root)
	solution := `package day01

import "strings"

func Parse(input string) []string { return strings.Fields(input) }
func Part1(values []string) int { return len(values) }
func Part2(values []string) int { return len(values) + 1 }
`
	if err := os.WriteFile(p.GoSolutionFile(2024, 1), []byte(solution), 0o644); err != nil {
		t.Fatal(err)
	}
	prepared, err := a.Prepare(context.Background(), root, 2024, 1, "")
	if err != nil {
		t.Fatal(err)
	}
	defer prepared.Close()
	result, err := prepared.RunPart(context.Background(), 1, []byte("a b c\n"), lang.RunOptions{Runs: 2})
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(result.Stdout) != "3" {
		t.Fatalf("got %q", result.Stdout)
	}
	if result.Timing == nil || !result.Timing.HasParse {
		t.Fatalf("expected parse timing, got %+v", result.Timing)
	}
	if result.Timing.Runs != 2 {
		t.Fatalf("expected 2 runs, got %+v", result.Timing)
	}
}

func TestRunIntegrationWithoutParse(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not installed")
	}
	root := t.TempDir()
	a := New()
	if _, err := a.Scaffold(context.Background(), root, 2024, 1, ""); err != nil {
		t.Fatal(err)
	}
	p := paths.New(root)
	solution := `package day01

import "strings"

func Part1(input string) int { return len(strings.Fields(input)) }
func Part2(input string) int { return len(input) }
`
	if err := os.WriteFile(p.GoSolutionFile(2024, 1), []byte(solution), 0o644); err != nil {
		t.Fatal(err)
	}
	prepared, err := a.Prepare(context.Background(), root, 2024, 1, "")
	if err != nil {
		t.Fatal(err)
	}
	defer prepared.Close()
	result, err := prepared.RunPart(context.Background(), 1, []byte("a b c\n"), lang.RunOptions{Runs: 2})
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(result.Stdout) != "3" {
		t.Fatalf("got %q", result.Stdout)
	}
	if result.Timing == nil || result.Timing.HasParse {
		t.Fatalf("expected timing without parse, got %+v", result.Timing)
	}
	if result.Timing.Runs != 2 {
		t.Fatalf("expected 2 runs, got %+v", result.Timing)
	}
}

func TestUserDependencyIsPickedUp(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not installed")
	}
	root := t.TempDir()
	dep := t.TempDir()
	if err := os.WriteFile(filepath.Join(dep, "go.mod"), []byte("module example.com/dep\n\ngo 1.22\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dep, "dep.go"), []byte("package dep\n\nconst Value = 42\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	a := New()
	if _, err := a.Scaffold(context.Background(), root, 2024, 1, ""); err != nil {
		t.Fatal(err)
	}
	p := paths.New(root)
	goMod := `module advent

go 1.22

require example.com/dep v0.0.0

replace example.com/dep => ` + dep + "\n"
	if err := os.WriteFile(p.GoModFile(), []byte(goMod), 0o644); err != nil {
		t.Fatal(err)
	}
	solution := `package day01

import "example.com/dep"

func Part1(input string) int { return dep.Value }
func Part2(input string) int { return dep.Value }
`
	if err := os.WriteFile(p.GoSolutionFile(2024, 1), []byte(solution), 0o644); err != nil {
		t.Fatal(err)
	}
	prepared, err := a.Prepare(context.Background(), root, 2024, 1, "")
	if err != nil {
		t.Fatal(err)
	}
	defer prepared.Close()
	result, err := prepared.RunPart(context.Background(), 1, []byte("ignored\n"), lang.RunOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(result.Stdout) != "42" {
		t.Fatalf("got %q", result.Stdout)
	}
}

func TestModulePathFromExistingGoMod(t *testing.T) {
	root := t.TempDir()
	a := New()
	p := paths.New(root)
	if err := os.MkdirAll(p.Go, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p.GoModFile(), []byte("module example.com/custom\n\ngo 1.22\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Scaffold(context.Background(), root, 2024, 1, ""); err != nil {
		t.Fatal(err)
	}
	main, _ := os.ReadFile(p.GoMainFile(2024, 1))
	if !strings.Contains(string(main), `day "example.com/custom/aoc2024/day01"`) {
		t.Fatalf("unexpected main:\n%s", main)
	}
	hiddenMod, _ := os.ReadFile(p.GoSupportModFile())
	if !strings.Contains(string(hiddenMod), "replace example.com/custom => ../../go") {
		t.Fatalf("unexpected hidden go.mod:\n%s", hiddenMod)
	}
}

func TestOldLayoutDetected(t *testing.T) {
	root := t.TempDir()
	p := paths.New(root)
	if err := os.MkdirAll(filepath.Join(p.Go, "internal", "aocrun"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p.Go, "internal", "aocrun", "aocrun.go"), []byte("package aocrun\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := New().Init(context.Background(), root, ""); !lang.IsOldLayout(err) {
		t.Fatalf("got %v, want old layout error", err)
	}
}

func TestWatchTargets(t *testing.T) {
	root := t.TempDir()
	a := New()
	p := paths.New(root)
	targets := a.WatchTargets(root, 2024, 1)
	want := map[string]bool{
		p.GoDayDir(2024, 1):           true,
		p.GoModFile():                 true,
		filepath.Join(p.Go, "go.sum"): true,
		p.GoRuntimeDir():              true,
		p.GoSupportModFile():          true,
	}
	if len(targets) != len(want) {
		t.Fatalf("got %v", targets)
	}
	for _, target := range targets {
		if !want[filepath.Clean(target)] {
			t.Fatalf("unexpected target %s", target)
		}
	}
}
