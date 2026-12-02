package csharp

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
	for _, path := range []string{p.CsProjectFile(), p.CsRunnerProjectFile(), p.CsRunnerRuntimeFile(), p.SupportGitignore()} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("missing %s: %v", path, err)
		}
	}
	if _, err := os.Stat(filepath.Join(p.Cs, "runner.csproj")); !os.IsNotExist(err) {
		t.Fatal("visible runner project should not exist")
	}
	if _, err := a.Scaffold(context.Background(), root, 2024, 1, ""); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{p.CsDayFile(2024, 1), p.CsRunnerProgramFile()} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("missing %s: %v", path, err)
		}
	}
	program, err := os.ReadFile(p.CsRunnerProgramFile())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(program), "Aoc2024.Day01") {
		t.Fatalf("unexpected generated program:\n%s", program)
	}
	day, err := os.ReadFile(p.CsDayFile(2024, 1))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"namespace Aoc2024;", "public static class Day01", "Part1", "Part2"} {
		if !strings.Contains(string(day), want) {
			t.Fatalf("generated day file missing %q:\n%s", want, day)
		}
	}
}

func TestTargetFrameworkIsPreserved(t *testing.T) {
	root := t.TempDir()
	p := paths.New(root)
	if err := os.MkdirAll(p.Cs, 0o755); err != nil {
		t.Fatal(err)
	}
	project := `<?xml version="1.0" encoding="utf-8"?>
<Project Sdk="Microsoft.NET.Sdk">
  <PropertyGroup>
    <TargetFramework>net9.0</TargetFramework>
  </PropertyGroup>
  <ItemGroup>
    <PackageReference Include="Example" Version="1.0.0" />
  </ItemGroup>
</Project>
`
	if err := os.WriteFile(p.CsProjectFile(), []byte(project), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := New().Init(context.Background(), root, ""); err != nil {
		t.Fatal(err)
	}
	runner, err := os.ReadFile(p.CsRunnerProjectFile())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(runner), "<TargetFramework>net9.0</TargetFramework>") {
		t.Fatalf("runner should mirror the user's target framework:\n%s", runner)
	}
	if !strings.Contains(string(runner), `Include="../../../cs/Advent.csproj"`) {
		t.Fatalf("runner should reference the user project:\n%s", runner)
	}
}

func TestExistingProjectIsReused(t *testing.T) {
	root := t.TempDir()
	p := paths.New(root)
	if err := os.MkdirAll(p.Cs, 0o755); err != nil {
		t.Fatal(err)
	}
	custom := filepath.Join(p.Cs, "Mine.csproj")
	if err := os.WriteFile(custom, []byte(`<Project Sdk="Microsoft.NET.Sdk"><PropertyGroup><TargetFramework>net8.0</TargetFramework></PropertyGroup></Project>`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := New().Init(context.Background(), root, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p.CsProjectFile()); !os.IsNotExist(err) {
		t.Fatal("advent should not create Advent.csproj when a project exists")
	}
	runner, err := os.ReadFile(p.CsRunnerProjectFile())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(runner), `Include="../../../cs/Mine.csproj"`) {
		t.Fatalf("runner should reference the existing project:\n%s", runner)
	}
}

func TestConsoleProjectIsRejected(t *testing.T) {
	root := t.TempDir()
	p := paths.New(root)
	if err := os.MkdirAll(p.Cs, 0o755); err != nil {
		t.Fatal(err)
	}
	project := `<Project Sdk="Microsoft.NET.Sdk"><PropertyGroup><OutputType>Exe</OutputType><TargetFramework>net8.0</TargetFramework></PropertyGroup></Project>`
	if err := os.WriteFile(p.CsProjectFile(), []byte(project), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := New().Init(context.Background(), root, "")
	if err == nil || !strings.Contains(err.Error(), "class library") {
		t.Fatalf("got %v, want class library error", err)
	}
}

func TestMultipleProjectsAreRejected(t *testing.T) {
	root := t.TempDir()
	p := paths.New(root)
	if err := os.MkdirAll(p.Cs, 0o755); err != nil {
		t.Fatal(err)
	}
	project := `<Project Sdk="Microsoft.NET.Sdk"><PropertyGroup><TargetFramework>net8.0</TargetFramework></PropertyGroup></Project>`
	for _, name := range []string{"One.csproj", "Two.csproj"} {
		if err := os.WriteFile(filepath.Join(p.Cs, name), []byte(project), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	_, err := New().Init(context.Background(), root, "")
	if err == nil || !strings.Contains(err.Error(), "more than one C# project") {
		t.Fatalf("got %v, want multiple project error", err)
	}
}

func TestRunIntegrationWithParse(t *testing.T) {
	requireDotnet(t)
	root := t.TempDir()
	a := New()
	if _, err := a.Scaffold(context.Background(), root, 2024, 1, ""); err != nil {
		t.Fatal(err)
	}
	p := paths.New(root)
	daySource := `namespace Aoc2024;

public static class Day01
{
    public static long[] Parse(string input) =>
        input.Split('\n', StringSplitOptions.RemoveEmptyEntries).Select(long.Parse).ToArray();

    public static object Part1(long[] values) => values.Sum();
    public static object Part2(long[] values) => values.Length;
}
`
	if err := os.WriteFile(p.CsDayFile(2024, 1), []byte(daySource), 0o644); err != nil {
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

func TestRunIntegrationWithoutParse(t *testing.T) {
	requireDotnet(t)
	root := t.TempDir()
	a := New()
	if _, err := a.Scaffold(context.Background(), root, 2024, 1, ""); err != nil {
		t.Fatal(err)
	}
	p := paths.New(root)
	daySource := `namespace Aoc2024;

public static class Day01
{
    public static object Part1(string input) => input.Trim().Length;
    public static object Part2(string input) => input.Length;
}
`
	if err := os.WriteFile(p.CsDayFile(2024, 1), []byte(daySource), 0o644); err != nil {
		t.Fatal(err)
	}
	prepared, err := a.Prepare(context.Background(), root, 2024, 1, "")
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

func requireDotnet(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("dotnet"); err != nil {
		t.Skip("dotnet is not installed")
	}
	if err := exec.Command("dotnet", "--version").Run(); err != nil {
		t.Skip("dotnet SDK is not available")
	}
}
