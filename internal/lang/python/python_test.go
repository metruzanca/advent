package python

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
	for _, path := range []string{p.PyRunnerFile(), p.SupportGitignore(), filepath.Join(p.Python, ".gitignore")} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("missing %s: %v", path, err)
		}
	}
	if _, err := os.Stat(filepath.Join(p.Python, "runner.py")); !os.IsNotExist(err) {
		t.Fatal("visible runtime should not exist")
	}
	if _, err := a.Scaffold(context.Background(), root, 2024, 1, ""); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{p.PyDayFile(2024, 1), p.PyPackageInitFile(2024)} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("missing %s: %v", path, err)
		}
	}
	day, err := os.ReadFile(p.PyDayFile(2024, 1))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"def part1", "def part2"} {
		if !strings.Contains(string(day), want) {
			t.Fatalf("generated day file missing %q:\n%s", want, day)
		}
	}
}

func TestRunIntegrationWithParse(t *testing.T) {
	pythonCmd := requirePython(t)
	root := t.TempDir()
	a := New()
	if _, err := a.Scaffold(context.Background(), root, 2024, 1, pythonCmd); err != nil {
		t.Fatal(err)
	}
	p := paths.New(root)
	daySource := `def parse(input: str) -> list[int]:
    return [int(line) for line in input.splitlines() if line]


def part1(values: list[int]) -> int:
    return sum(values)


def part2(values: list[int]) -> int:
    return len(values)
`
	if err := os.WriteFile(p.PyDayFile(2024, 1), []byte(daySource), 0o644); err != nil {
		t.Fatal(err)
	}
	prepared, err := a.Prepare(context.Background(), root, 2024, 1, pythonCmd)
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

func TestRunIntegrationWithoutParse(t *testing.T) {
	pythonCmd := requirePython(t)
	root := t.TempDir()
	a := New()
	if _, err := a.Scaffold(context.Background(), root, 2024, 1, pythonCmd); err != nil {
		t.Fatal(err)
	}
	p := paths.New(root)
	daySource := `def part1(input: str) -> int:
    return len(input.strip())


def part2(input: str) -> int:
    return input.count("\n")
`
	if err := os.WriteFile(p.PyDayFile(2024, 1), []byte(daySource), 0o644); err != nil {
		t.Fatal(err)
	}
	prepared, err := a.Prepare(context.Background(), root, 2024, 1, pythonCmd)
	if err != nil {
		t.Fatal(err)
	}
	defer prepared.Close()
	result, err := prepared.RunPart(context.Background(), 1, []byte("abc\n"), lang.RunOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(result.Stdout) != "3" {
		t.Fatalf("got %q", result.Stdout)
	}
	if result.Timing == nil || result.Timing.HasParse {
		t.Fatalf("expected timing without parse, got %+v", result.Timing)
	}
	if result.Timing.Solve <= 0 {
		t.Fatalf("expected solve timing, got %+v", result.Timing)
	}
}

func TestRunRejectsNone(t *testing.T) {
	pythonCmd := requirePython(t)
	root := t.TempDir()
	a := New()
	if _, err := a.Scaffold(context.Background(), root, 2024, 1, pythonCmd); err != nil {
		t.Fatal(err)
	}
	p := paths.New(root)
	daySource := `def part1(input: str):
    return None


def part2(input: str) -> int:
    return 1
`
	if err := os.WriteFile(p.PyDayFile(2024, 1), []byte(daySource), 0o644); err != nil {
		t.Fatal(err)
	}
	prepared, err := a.Prepare(context.Background(), root, 2024, 1, pythonCmd)
	if err != nil {
		t.Fatal(err)
	}
	defer prepared.Close()
	if _, err := prepared.RunPart(context.Background(), 1, []byte("x\n"), lang.RunOptions{}); err == nil || !strings.Contains(err.Error(), "returned None") {
		t.Fatalf("got %v, want None error", err)
	}
}

func requirePython(t *testing.T) string {
	t.Helper()
	for _, name := range []string{"python3", "python"} {
		if _, err := exec.LookPath(name); err != nil {
			continue
		}
		out, err := exec.Command(name, "--version").CombinedOutput()
		if err != nil {
			continue
		}
		if strings.HasPrefix(strings.TrimSpace(string(out)), "Python 3") {
			return name
		}
	}
	t.Skip("python 3 is not installed")
	return ""
}
