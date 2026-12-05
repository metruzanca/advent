package scala

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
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
	for _, path := range []string{p.ScalaProjectFile(), p.ScalaRuntimeFile(), p.SupportGitignore(), filepath.Join(p.Scala, ".gitignore")} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("missing %s: %v", path, err)
		}
	}
	if _, err := os.Stat(filepath.Join(p.Scala, "advent_runtime.scala")); !os.IsNotExist(err) {
		t.Fatal("visible runtime should not exist")
	}
	project, err := os.ReadFile(p.ScalaProjectFile())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(project), "//> using scala 3") {
		t.Fatalf("unexpected project file:\n%s", project)
	}

	if _, err := a.Scaffold(context.Background(), root, 2024, 1, ""); err != nil {
		t.Fatal(err)
	}
	day, err := os.ReadFile(p.ScalaDayFile(2024, 1))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"package aoc2024", "object Day01", "part1", "part2"} {
		if !strings.Contains(string(day), want) {
			t.Fatalf("generated day file missing %q:\n%s", want, day)
		}
	}
	runtimeSource, err := os.ReadFile(p.ScalaRuntimeFile())
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"object AdventRuntime", "ADVENT_TIMING", "parse_ns="} {
		if !strings.Contains(string(runtimeSource), want) {
			t.Fatalf("generated runtime missing %q:\n%s", want, runtimeSource)
		}
	}
}

func TestTool(t *testing.T) {
	tool := New().Tool()
	if tool.Default != "scala-cli" {
		t.Fatalf("got default %q, want scala-cli", tool.Default)
	}
	found := false
	for _, candidate := range tool.Candidates {
		if candidate == "scala-cli" {
			found = true
		}
	}
	if !found {
		t.Fatalf("scala-cli missing from candidates: %v", tool.Candidates)
	}
}

func TestRejectsLegacyScalaRunner(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses shell scripts")
	}
	dir := t.TempDir()
	writeScript(t, dir, "scala", "Scala code runner version 2.13.12")
	writeScript(t, dir, "scala-cli", "Scala CLI version: 1.19.0")
	t.Setenv("PATH", dir)

	root := t.TempDir()
	if _, err := New().Prepare(context.Background(), root, 2024, 1, "scala"); err == nil || !strings.Contains(err.Error(), "not Scala CLI") {
		t.Fatalf("got %v, want legacy runner error", err)
	}

	_, err := New().Prepare(context.Background(), root, 2024, 1, "scala-cli")
	if err == nil || !strings.Contains(err.Error(), "no Scala solution") {
		t.Fatalf("got %v, want missing day error", err)
	}
}

func TestRunIntegrationWithParse(t *testing.T) {
	scalaCmd := requireScalaCLI(t)
	root := t.TempDir()
	a := New()
	if _, err := a.Scaffold(context.Background(), root, 2024, 1, scalaCmd); err != nil {
		t.Fatal(err)
	}
	p := paths.New(root)
	daySource := `package aoc2024

object Day01 {
  def parse(input: String): Seq[Long] =
    input.linesIterator.filter(_.nonEmpty).map(_.toLong).toSeq

  def part1(values: Seq[Long]): Long = values.sum

  def part2(values: Seq[Long]): Long = values.size.toLong
}
`
	if err := os.WriteFile(p.ScalaDayFile(2024, 1), []byte(daySource), 0o644); err != nil {
		t.Fatal(err)
	}
	prepared, err := a.Prepare(context.Background(), root, 2024, 1, scalaCmd)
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

	second, err := prepared.RunPart(context.Background(), 2, []byte("1\n2\n3\n"), lang.RunOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(second.Stdout) != "3" {
		t.Fatalf("part 2 got %q", second.Stdout)
	}
}

func TestRunIntegrationWithoutParse(t *testing.T) {
	scalaCmd := requireScalaCLI(t)
	root := t.TempDir()
	a := New()
	if _, err := a.Scaffold(context.Background(), root, 2024, 1, scalaCmd); err != nil {
		t.Fatal(err)
	}
	p := paths.New(root)
	daySource := `package aoc2024

object Day01 {
  def part1(input: String): Int = input.trim.length
  def part2(input: String): Int = input.length
}
`
	if err := os.WriteFile(p.ScalaDayFile(2024, 1), []byte(daySource), 0o644); err != nil {
		t.Fatal(err)
	}
	prepared, err := a.Prepare(context.Background(), root, 2024, 1, scalaCmd)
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

func TestRunIntegrationTodo(t *testing.T) {
	scalaCmd := requireScalaCLI(t)
	root := t.TempDir()
	a := New()
	if _, err := a.Scaffold(context.Background(), root, 2024, 1, scalaCmd); err != nil {
		t.Fatal(err)
	}
	prepared, err := a.Prepare(context.Background(), root, 2024, 1, scalaCmd)
	if err != nil {
		t.Fatal(err)
	}
	defer prepared.Close()
	result, err := prepared.RunPart(context.Background(), 1, []byte("1\n"), lang.RunOptions{})
	if err == nil {
		t.Fatal("expected the scaffolded part to fail")
	}
	if !lang.IsTodoOutput(result.Stderr) && !lang.IsTodoOutput(err.Error()) {
		t.Fatalf("expected todo output, got stderr %q and error %v", result.Stderr, err)
	}
}

func requireScalaCLI(t *testing.T) string {
	t.Helper()
	if os.Getenv("ADVENT_INTEGRATION") == "" {
		t.Skip("set ADVENT_INTEGRATION=1 to run Scala integration tests")
	}
	for _, name := range []string{"scala-cli", "scala"} {
		if _, err := exec.LookPath(name); err != nil {
			continue
		}
		out, err := exec.Command(name, "--version").CombinedOutput()
		if err == nil && strings.Contains(string(out), "Scala CLI") {
			return name
		}
	}
	t.Skip("Scala CLI is not installed")
	return ""
}

func writeScript(t *testing.T, dir, name, output string) {
	t.Helper()
	path := filepath.Join(dir, name)
	content := "#!/bin/sh\necho '" + output + "'\n"
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
}
