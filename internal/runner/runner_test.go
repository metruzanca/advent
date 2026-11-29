package runner

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/metruzanca/advent/internal/aoc"
	"github.com/metruzanca/advent/internal/day"
	"github.com/metruzanca/advent/internal/paths"
)

func TestEnsureInputDownloadsEmptyFile(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		_, _ = w.Write([]byte("downloaded input\n"))
	}))
	defer server.Close()

	root := t.TempDir()
	p := paths.New(root)
	input := p.InputFile(2024, 1)
	if err := os.MkdirAll(filepath.Dir(input), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(input, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	client := aoc.New("token")
	client.BaseURL = server.URL
	r := &Runner{Root: root, Paths: p, AOC: client, Out: io.Discard, Err: io.Discard}
	r.ensureInput(context.Background(), day.Target{Year: 2024, Day: 1})

	data, err := os.ReadFile(input)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "downloaded input\n" {
		t.Fatalf("got %q", data)
	}
	if requests.Load() != 1 {
		t.Fatalf("got %d requests", requests.Load())
	}
}

func TestEnsureInputDoesNotOverwriteNonEmptyFile(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		_, _ = w.Write([]byte("new input\n"))
	}))
	defer server.Close()

	root := t.TempDir()
	p := paths.New(root)
	input := p.InputFile(2024, 1)
	if err := os.MkdirAll(filepath.Dir(input), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(input, []byte("my input\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	client := aoc.New("token")
	client.BaseURL = server.URL
	r := &Runner{Root: root, Paths: p, AOC: client, Out: io.Discard, Err: io.Discard}
	r.ensureInput(context.Background(), day.Target{Year: 2024, Day: 1})

	data, _ := os.ReadFile(input)
	if string(data) != "my input\n" {
		t.Fatalf("got %q", data)
	}
	if requests.Load() != 0 {
		t.Fatalf("got %d requests, want 0", requests.Load())
	}
}

func TestEnsureInputCreatesEmptyFileWithoutSession(t *testing.T) {
	root := t.TempDir()
	p := paths.New(root)
	r := &Runner{Root: root, Paths: p, Out: io.Discard, Err: io.Discard}
	r.ensureInput(context.Background(), day.Target{Year: 2024, Day: 1})
	input := p.InputFile(2024, 1)
	info, err := os.Stat(input)
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() != 0 {
		t.Fatalf("got size %d", info.Size())
	}
}

func TestEnsureExample(t *testing.T) {
	root := t.TempDir()
	p := paths.New(root)
	r := &Runner{Root: root, Paths: p, Out: io.Discard, Err: io.Discard}
	r.ensureExample(day.Target{Year: 2024, Day: 1})
	if _, err := os.Stat(p.ExampleFile(2024, 1)); err != nil {
		t.Fatal(err)
	}
}

func TestRunRejectsEmptyInput(t *testing.T) {
	root := t.TempDir()
	p := paths.New(root)
	if err := os.MkdirAll(filepath.Dir(p.InputFile(2024, 1)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p.InputFile(2024, 1), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	r := &Runner{Root: root, Paths: p, Out: io.Discard, Err: io.Discard}
	err := r.Run(context.Background(), day.Target{Year: 2024, Day: 1}, []string{"go"}, false)
	if err == nil {
		t.Fatal("expected an error")
	}
}
