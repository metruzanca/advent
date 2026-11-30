package toolchain

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/metruzanca/advent/internal/lang"
)

func TestDiscoverFiltersAndDedupes(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses shell scripts")
	}
	dir := t.TempDir()
	writeScript(t, dir, "python3", "Python 3.14.10")
	writeScript(t, dir, "python3.10", "Python 3.10.13")
	writeScript(t, dir, "python3.7", "Python 3.7.17")
	if err := os.Symlink(filepath.Join(dir, "python3"), filepath.Join(dir, "python")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)

	tool := lang.Tool{
		Default:        "python3",
		Candidates:     []string{"python3", "python", "python3.10", "python3.7"},
		VersionArgs:    []string{"--version"},
		MinimumVersion: "3.9",
	}
	got := Discover(context.Background(), tool)
	want := []Candidate{
		{Name: "python3", Version: "Python 3.14.10"},
		{Name: "python3.10", Version: "Python 3.10.13"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("candidate %d: got %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestDiscoverIgnoresMissingTools(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	tool := lang.Tool{Default: "go", Candidates: []string{"go"}, VersionArgs: []string{"version"}}
	if got := Discover(context.Background(), tool); len(got) != 0 {
		t.Fatalf("got %+v, want none", got)
	}
}

func TestChooseNonInteractive(t *testing.T) {
	tool := lang.Tool{Default: "node"}
	candidates := []Candidate{
		{Name: "node", Version: "v22.11.0"},
		{Name: "bun", Version: "1.1.30"},
	}
	cases := []struct {
		name       string
		candidates []Candidate
		current    string
		want       string
	}{
		{"first detected", candidates, "", "node"},
		{"keeps configured", candidates, "bun", "bun"},
		{"configured wins without detection", nil, "deno", "deno"},
		{"default without detection", nil, "", "node"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Choose(context.Background(), "js", tool, tc.candidates, tc.current, nil, io.Discard, false)
			if err != nil {
				t.Fatal(err)
			}
			if got.Name != tc.want {
				t.Fatalf("got %q, want %q", got.Name, tc.want)
			}
		})
	}
}

func TestFirstLine(t *testing.T) {
	cases := map[string]string{
		"deno 2.1.1 (stable, release, x86_64-unknown-linux-gnu)\nextra": "deno 2.1.1",
		"  \nPython 3.14.10\n": "Python 3.14.10",
		"":                     "",
	}
	for input, want := range cases {
		if got := firstLine(input); got != want {
			t.Fatalf("firstLine(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestCompatible(t *testing.T) {
	cases := []struct {
		version string
		minimum string
		want    bool
	}{
		{"Python 3.8.18", "3.9", false},
		{"Python 3.9.0", "3.9", true},
		{"Python 3.10.0", "3.9", true},
		{"Python 3.14.10", "3.9", true},
		{"Python 4.0.0", "3.9", true},
		{"go version go1.27.4 linux/amd64", "", true},
		{"something odd", "3.9", true},
	}
	for _, tc := range cases {
		if got := compatible(tc.version, tc.minimum); got != tc.want {
			t.Fatalf("compatible(%q, %q) = %v, want %v", tc.version, tc.minimum, got, tc.want)
		}
	}
}

func writeScript(t *testing.T, dir, name, output string) {
	t.Helper()
	path := filepath.Join(dir, name)
	content := "#!/bin/sh\necho '" + output + "'\n"
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
}
