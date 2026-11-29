package golang

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/metruzanca/advent/internal/paths"
)

func TestInitAndScaffold(t *testing.T) {
	root := t.TempDir()
	a := New()
	if _, err := a.Init(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	p := paths.New(root)
	for _, path := range []string{p.GoModFile(), p.GoRuntimeFile()} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("missing %s: %v", path, err)
		}
	}
	if _, err := a.Scaffold(context.Background(), root, 2024, 1); err != nil {
		t.Fatal(err)
	}
	solution, err := os.ReadFile(p.GoSolutionFile(2024, 1))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(solution), "func Part1") {
		t.Fatalf("unexpected solution:\n%s", solution)
	}
	main, err := os.ReadFile(p.GoMainFile(2024, 1))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(main), "aocrun.MainNoParse(Part1, Part2)") {
		t.Fatalf("unexpected main:\n%s", main)
	}
}

func TestParseDetection(t *testing.T) {
	root := t.TempDir()
	a := New()
	if _, err := a.Scaffold(context.Background(), root, 2024, 1); err != nil {
		t.Fatal(err)
	}
	p := paths.New(root)
	solution := `package main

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
	if _, err := a.Scaffold(context.Background(), root, 2024, 1); err != nil {
		t.Fatal(err)
	}
	main, _ := os.ReadFile(p.GoMainFile(2024, 1))
	if !strings.Contains(string(main), "aocrun.Main(Parse, Part1, Part2)") {
		t.Fatalf("unexpected main:\n%s", main)
	}

	solution = `package main

func Parse(input string) ([]int, error) { return []int{1}, nil }
func Part1(input []int) int { return len(input) }
func Part2(input []int) int { return len(input) }
`
	if err := os.WriteFile(p.GoSolutionFile(2024, 1), []byte(solution), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Scaffold(context.Background(), root, 2024, 1); err != nil {
		t.Fatal(err)
	}
	main, _ = os.ReadFile(p.GoMainFile(2024, 1))
	if !strings.Contains(string(main), "aocrun.MainErr(Parse, Part1, Part2)") {
		t.Fatalf("unexpected main:\n%s", main)
	}
}

func TestParseInTestFileIsIgnored(t *testing.T) {
	root := t.TempDir()
	a := New()
	if _, err := a.Scaffold(context.Background(), root, 2024, 1); err != nil {
		t.Fatal(err)
	}
	p := paths.New(root)
	testFile := filepath.Join(p.GoDayDir(2024, 1), "solution_test.go")
	if err := os.WriteFile(testFile, []byte("package main\n\nfunc Parse(input string) []string { return nil }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Scaffold(context.Background(), root, 2024, 1); err != nil {
		t.Fatal(err)
	}
	main, _ := os.ReadFile(p.GoMainFile(2024, 1))
	if !strings.Contains(string(main), "aocrun.MainNoParse(Part1, Part2)") {
		t.Fatalf("unexpected main:\n%s", main)
	}
}

func TestInvalidParseSignature(t *testing.T) {
	root := t.TempDir()
	a := New()
	if _, err := a.Scaffold(context.Background(), root, 2024, 1); err != nil {
		t.Fatal(err)
	}
	p := paths.New(root)
	solution := `package main

func Parse(input int) []int { return nil }
func Part1(input []int) int { return len(input) }
func Part2(input []int) int { return len(input) }
`
	if err := os.WriteFile(p.GoSolutionFile(2024, 1), []byte(solution), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Scaffold(context.Background(), root, 2024, 1); err == nil {
		t.Fatal("expected an invalid Parse signature to fail")
	}
}

func TestRunIntegration(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not installed")
	}
	root := t.TempDir()
	a := New()
	if _, err := a.Scaffold(context.Background(), root, 2024, 1); err != nil {
		t.Fatal(err)
	}
	p := paths.New(root)
	solution := `package main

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
	prepared, err := a.Prepare(context.Background(), root, 2024, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer prepared.Close()

	result, err := prepared.RunPart(context.Background(), 1, []byte("1 2 3\n"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(result.Stdout) != "6" {
		t.Fatalf("got %q", result.Stdout)
	}
	result, err = prepared.RunPart(context.Background(), 2, []byte("1 2 3\n"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(result.Stdout) != "3" {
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
	if _, err := a.Scaffold(context.Background(), root, 2024, 1); err != nil {
		t.Fatal(err)
	}
	main, _ := os.ReadFile(p.GoMainFile(2024, 1))
	if !strings.Contains(string(main), `"example.com/custom/internal/aocrun"`) {
		t.Fatalf("unexpected main:\n%s", main)
	}
}

func TestWatchTargets(t *testing.T) {
	root := t.TempDir()
	a := New()
	p := paths.New(root)
	targets := a.WatchTargets(root, 2024, 1)
	want := map[string]bool{
		p.GoDayDir(2024, 1): true,
		p.GoRuntimeDir():    true,
		p.GoModFile():       true,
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
