package watch

import (
	"path/filepath"
	"testing"
)

func TestMatchExactFile(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "inputs", "01.txt")
	lang, ok := match(path, map[string]string{path: ""}, nil)
	if !ok || lang != "" {
		t.Fatalf("got %q %v", lang, ok)
	}
}

func TestMatchDirectory(t *testing.T) {
	root := t.TempDir()
	dayDir := filepath.Join(root, "go", "aoc2024", "day01")
	path := filepath.Join(dayDir, "solution.go")
	lang, ok := match(path, nil, map[string]string{dayDir: "go"})
	if !ok || lang != "go" {
		t.Fatalf("got %q %v", lang, ok)
	}
}

func TestMatchUsesLongestPrefix(t *testing.T) {
	root := t.TempDir()
	parent := filepath.Join(root, "src")
	child := filepath.Join(parent, "aoc_2024")
	path := filepath.Join(child, "day_01.gleam")
	lang, ok := match(path, nil, map[string]string{parent: "js", child: "gleam"})
	if !ok || lang != "gleam" {
		t.Fatalf("got %q %v", lang, ok)
	}
}

func TestIsGenerated(t *testing.T) {
	for _, path := range []string{"main.go", "advent_runner_2024_01.gleam"} {
		if !isGenerated(path) {
			t.Fatalf("%s should be generated", path)
		}
	}
	for _, path := range []string{"solution.go", "day01.js", "day_01.gleam"} {
		if isGenerated(path) {
			t.Fatalf("%s should not be generated", path)
		}
	}
}

func TestMatchOutside(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "go")
	path := filepath.Join(root, "js", "day01.js")
	if _, ok := match(path, nil, map[string]string{dir: "go"}); ok {
		t.Fatal("expected no match")
	}
}
