package javascript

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
	if _, err := a.Init(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	p := paths.New(root)
	for _, path := range []string{p.JSPackageFile(), p.JSRuntimeFile(), p.SupportGitignore()} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("missing %s: %v", path, err)
		}
	}
	if _, err := os.Stat(filepath.Join(p.JS, "advent_runtime.mjs")); !os.IsNotExist(err) {
		t.Fatal("visible runtime should not exist")
	}
	pkg, _ := os.ReadFile(p.JSPackageFile())
	if !strings.Contains(string(pkg), `"type": "module"`) {
		t.Fatalf("unexpected package.json:\n%s", pkg)
	}
	if _, err := a.Scaffold(context.Background(), root, 2024, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p.JSDayFile(2024, 1)); err != nil {
		t.Fatal(err)
	}
}

func TestExistingPackageJSONIsMerged(t *testing.T) {
	root := t.TempDir()
	a := New()
	p := paths.New(root)
	if err := os.MkdirAll(p.JS, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p.JSPackageFile(), []byte(`{"name":"mine","type":"commonjs"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Init(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	pkg, _ := os.ReadFile(p.JSPackageFile())
	if !strings.Contains(string(pkg), `"name": "mine"`) || !strings.Contains(string(pkg), `"type": "module"`) {
		t.Fatalf("unexpected package.json:\n%s", pkg)
	}
}

func TestOldLayoutDetected(t *testing.T) {
	root := t.TempDir()
	p := paths.New(root)
	if err := os.MkdirAll(p.JS, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p.JS, "advent_runtime.mjs"), []byte("// old\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := New().Init(context.Background(), root); !lang.IsOldLayout(err) {
		t.Fatalf("got %v, want old layout error", err)
	}
}

func TestRunIntegrationWithParse(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node is not installed")
	}
	root := t.TempDir()
	a := New()
	if _, err := a.Scaffold(context.Background(), root, 2024, 1); err != nil {
		t.Fatal(err)
	}
	p := paths.New(root)
	daySource := `export function parse(input) {
  return input.trim().split("\n").map(Number);
}

export function part1(values) {
  return values.reduce((total, value) => total + value, 0);
}

export function part2(values) {
  return values.length;
}
`
	if err := os.WriteFile(p.JSDayFile(2024, 1), []byte(daySource), 0o644); err != nil {
		t.Fatal(err)
	}
	prepared, err := a.Prepare(context.Background(), root, 2024, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer prepared.Close()
	result, err := prepared.RunPart(context.Background(), 1, []byte("1\n2\n3\n"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(result.Stdout) != "6" {
		t.Fatalf("got %q", result.Stdout)
	}
	if result.Timing == nil || !result.Timing.HasParse {
		t.Fatalf("expected parse timing, got %+v", result.Timing)
	}
	if result.Timing.Solve <= 0 {
		t.Fatalf("expected solve timing, got %+v", result.Timing)
	}
}

func TestRunIntegrationWithoutParse(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node is not installed")
	}
	root := t.TempDir()
	a := New()
	if _, err := a.Scaffold(context.Background(), root, 2024, 1); err != nil {
		t.Fatal(err)
	}
	p := paths.New(root)
	daySource := `export function part1(input) { return input.trim().length; }
export function part2(input) { return input.split("\n").length; }
`
	if err := os.WriteFile(p.JSDayFile(2024, 1), []byte(daySource), 0o644); err != nil {
		t.Fatal(err)
	}
	prepared, err := a.Prepare(context.Background(), root, 2024, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer prepared.Close()
	result, err := prepared.RunPart(context.Background(), 1, []byte("abc\n"))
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

func TestNodeModulesResolvedFromDayFile(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node is not installed")
	}
	root := t.TempDir()
	a := New()
	if _, err := a.Scaffold(context.Background(), root, 2024, 1); err != nil {
		t.Fatal(err)
	}
	p := paths.New(root)
	moduleDir := filepath.Join(p.JS, "node_modules", "user-package")
	if err := os.MkdirAll(moduleDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(moduleDir, "package.json"), []byte(`{"name":"user-package","type":"module","main":"index.js"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(moduleDir, "index.js"), []byte("export const Value = 42;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	daySource := `import { Value } from "user-package";
export function part1(input) { return Value; }
export function part2(input) { return Value; }
`
	if err := os.WriteFile(p.JSDayFile(2024, 1), []byte(daySource), 0o644); err != nil {
		t.Fatal(err)
	}
	prepared, err := a.Prepare(context.Background(), root, 2024, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer prepared.Close()
	result, err := prepared.RunPart(context.Background(), 1, []byte("ignored\n"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(result.Stdout) != "42" {
		t.Fatalf("got %q", result.Stdout)
	}
}
