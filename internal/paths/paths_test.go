package paths

import (
	"path/filepath"
	"testing"
)

func TestSupportPaths(t *testing.T) {
	root := t.TempDir()
	p := New(root)
	if got, want := p.SupportDir(), filepath.Join(root, ".advent"); got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
	if !p.IsSupport(p.GoRuntimeFile()) {
		t.Fatal("go runtime should be support")
	}
	if !p.IsSupport(p.GleamRunnerFile(2024, 1)) {
		t.Fatal("gleam runner should be support")
	}
	if !p.IsSupport(p.JSRuntimeFile()) {
		t.Fatal("js runtime should be support")
	}
	if !p.IsSupport(p.CsRunnerRuntimeFile()) {
		t.Fatal("cs runtime should be support")
	}
	if !p.IsSupport(p.PyRunnerFile()) {
		t.Fatal("python runtime should be support")
	}
	if !p.IsSupport(p.ScalaRuntimeFile()) {
		t.Fatal("scala runtime should be support")
	}
	if p.IsSupport(p.ScalaDayFile(2024, 1)) {
		t.Fatal("scala solution should not be support")
	}
	if p.IsSupport(p.GoSolutionFile(2024, 1)) {
		t.Fatal("go solution should not be support")
	}
	if p.IsSupport(filepath.Join(root, "inputs")) {
		t.Fatal("inputs should not be support")
	}
}

func TestDayPaths(t *testing.T) {
	root := t.TempDir()
	p := New(root)
	if got, want := p.GoPackageName(1), "day01"; got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
	if got, want := p.GoMainPackage(2024, 1), "./cmd/2024_01"; got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
	if got, want := p.GleamRunnerModule(2024, 1), "advent_runner_2024_01"; got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
	if got, want := p.PyModuleName(2024, 1), "aoc2024.day01"; got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
	if got, want := p.ExamplesFile(2024, 1), filepath.Join(root, "inputs", "2024", "01.examples.toml"); got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}
