package runner

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/metruzanca/advent/internal/aoc"
	"github.com/metruzanca/advent/internal/day"
	"github.com/metruzanca/advent/internal/lang"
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
	if _, err := r.Run(context.Background(), day.Target{Year: 2024, Day: 1}, []string{"go"}, false); err == nil {
		t.Fatal("expected an error")
	}
}

type fakeAdapter struct {
	name      string
	outputs   map[int]string
	timings   map[int]*lang.Timing
	durations map[int]time.Duration
	failPart  int
}

func (f *fakeAdapter) Name() string { return f.name }

func (f *fakeAdapter) Init(context.Context, string) (lang.ScaffoldResult, error) {
	return lang.ScaffoldResult{}, nil
}

func (f *fakeAdapter) Scaffold(context.Context, string, int, int) (lang.ScaffoldResult, error) {
	return lang.ScaffoldResult{}, nil
}

func (f *fakeAdapter) Prepare(context.Context, string, int, int) (lang.Prepared, error) {
	return &fakePrepared{
		outputs:   f.outputs,
		timings:   f.timings,
		durations: f.durations,
		failPart:  f.failPart,
	}, nil
}

func (f *fakeAdapter) WatchTargets(string, int, int) []string { return nil }

type fakePrepared struct {
	outputs   map[int]string
	timings   map[int]*lang.Timing
	durations map[int]time.Duration
	failPart  int
}

func (p *fakePrepared) RunPart(_ context.Context, part int, _ []byte) (lang.RunResult, error) {
	if part == p.failPart {
		return lang.RunResult{}, errors.New("boom")
	}
	return lang.RunResult{
		Stdout:   p.outputs[part],
		Timing:   p.timings[part],
		Duration: p.durations[part],
	}, nil
}

func (p *fakePrepared) Close() error { return nil }

func TestRunReport(t *testing.T) {
	root := t.TempDir()
	p := paths.New(root)
	if err := os.MkdirAll(filepath.Dir(p.InputFile(2024, 1)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p.InputFile(2024, 1), []byte("input\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	adapter := &fakeAdapter{name: "go", outputs: map[int]string{1: "11", 2: "22"}}
	r := &Runner{
		Root:     root,
		Paths:    p,
		Adapters: map[string]lang.Adapter{"go": adapter},
		Out:      io.Discard,
		Err:      io.Discard,
	}
	report, err := r.Run(context.Background(), day.Target{Year: 2024, Day: 1}, []string{"go"}, false)
	if err != nil {
		t.Fatal(err)
	}
	if report.Results["go"][1] != "11" || report.Results["go"][2] != "22" {
		t.Fatalf("unexpected report: %+v", report)
	}
}

func TestRunShowsSavedAssertions(t *testing.T) {
	root := t.TempDir()
	p := paths.New(root)
	if err := os.MkdirAll(filepath.Dir(p.InputFile(2024, 1)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p.InputFile(2024, 1), []byte("input\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	adapter := &fakeAdapter{name: "go", outputs: map[int]string{1: "11", 2: "22"}}
	var out bytes.Buffer
	r := &Runner{
		Root:     root,
		Paths:    p,
		Adapters: map[string]lang.Adapter{"go": adapter},
		Out:      &out,
		Err:      io.Discard,
		Expected: map[string]map[int]string{"go": {1: "11", 2: "99"}},
	}
	if _, err := r.Run(context.Background(), day.Target{Year: 2024, Day: 1}, []string{"go"}, false); err != nil {
		t.Fatal(err)
	}
	output := out.String()
	if !strings.Contains(output, "saved 11 == 11 (match)") {
		t.Fatalf("missing match assertion:\n%s", output)
	}
	if !strings.Contains(output, "saved 99 != 22 (mismatch)") {
		t.Fatalf("missing mismatch assertion:\n%s", output)
	}
}

func TestRunShowsTimings(t *testing.T) {
	root := t.TempDir()
	p := paths.New(root)
	if err := os.MkdirAll(filepath.Dir(p.InputFile(2024, 1)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p.InputFile(2024, 1), []byte("input\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	adapter := &fakeAdapter{
		name:    "go",
		outputs: map[int]string{1: "11", 2: "22"},
		timings: map[int]*lang.Timing{
			1: {Parse: 5 * time.Millisecond, Solve: 10 * time.Millisecond, HasParse: true},
			2: {Parse: 6 * time.Millisecond, Solve: 20 * time.Millisecond, HasParse: true},
		},
	}
	var out bytes.Buffer
	r := &Runner{
		Root:       root,
		Paths:      p,
		Adapters:   map[string]lang.Adapter{"go": adapter},
		Out:        &out,
		Err:        io.Discard,
		ShowTiming: true,
	}
	if _, err := r.Run(context.Background(), day.Target{Year: 2024, Day: 1}, []string{"go"}, false); err != nil {
		t.Fatal(err)
	}
	output := out.String()
	for _, want := range []string{"parse: 5ms", "part 1: 11 (10ms)", "part 2: 22 (20ms)"} {
		if !strings.Contains(output, want) {
			t.Fatalf("missing %q:\n%s", want, output)
		}
	}
	if strings.Count(output, "parse:") != 1 {
		t.Fatalf("parse timing should be shown once:\n%s", output)
	}
	if strings.Contains(output, "parse: 6ms") {
		t.Fatalf("second parse timing should not be shown:\n%s", output)
	}
}

func TestRunHidesTimingsByDefault(t *testing.T) {
	root := t.TempDir()
	p := paths.New(root)
	if err := os.MkdirAll(filepath.Dir(p.InputFile(2024, 1)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p.InputFile(2024, 1), []byte("input\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	adapter := &fakeAdapter{
		name:    "go",
		outputs: map[int]string{1: "11", 2: "22"},
		timings: map[int]*lang.Timing{
			1: {Parse: 5 * time.Millisecond, Solve: 10 * time.Millisecond, HasParse: true},
			2: {Parse: 6 * time.Millisecond, Solve: 20 * time.Millisecond, HasParse: true},
		},
	}
	var out bytes.Buffer
	r := &Runner{
		Root:     root,
		Paths:    p,
		Adapters: map[string]lang.Adapter{"go": adapter},
		Out:      &out,
		Err:      io.Discard,
	}
	if _, err := r.Run(context.Background(), day.Target{Year: 2024, Day: 1}, []string{"go"}, false); err != nil {
		t.Fatal(err)
	}
	output := out.String()
	for _, unwanted := range []string{"parse:", "(10ms)", "(20ms)"} {
		if strings.Contains(output, unwanted) {
			t.Fatalf("unexpected %q:\n%s", unwanted, output)
		}
	}
}

func TestRunTimingComparisons(t *testing.T) {
	root := t.TempDir()
	p := paths.New(root)
	if err := os.MkdirAll(filepath.Dir(p.InputFile(2024, 1)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p.InputFile(2024, 1), []byte("input\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	adapter := &fakeAdapter{
		name:    "go",
		outputs: map[int]string{1: "11", 2: "22"},
		timings: map[int]*lang.Timing{
			1: {Parse: 5 * time.Millisecond, Solve: 10 * time.Millisecond, HasParse: true},
			2: {Parse: 6 * time.Millisecond, Solve: 20 * time.Millisecond, HasParse: true},
		},
	}
	var out bytes.Buffer
	r := &Runner{
		Root:       root,
		Paths:      p,
		Adapters:   map[string]lang.Adapter{"go": adapter},
		Out:        &out,
		Err:        io.Discard,
		ShowTiming: true,
		ExpectedTiming: map[string]TimingExpectation{
			"go": {
				Parse:    4 * time.Millisecond,
				HasParse: true,
				Parts: map[int]time.Duration{
					1: 12 * time.Millisecond,
					2: 15 * time.Millisecond,
				},
			},
		},
	}
	if _, err := r.Run(context.Background(), day.Target{Year: 2024, Day: 1}, []string{"go"}, false); err != nil {
		t.Fatal(err)
	}
	output := out.String()
	for _, want := range []string{
		"time: saved 4ms -> 5ms (slower by 1ms)",
		"time: saved 12ms -> 10ms (faster by 2ms)",
		"time: saved 15ms -> 20ms (slower by 5ms)",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("missing %q:\n%s", want, output)
		}
	}
}

func TestRunSkipsSavedAssertionsForExample(t *testing.T) {
	root := t.TempDir()
	p := paths.New(root)
	if err := os.MkdirAll(filepath.Dir(p.ExampleFile(2024, 1)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p.ExampleFile(2024, 1), []byte("example input\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	adapter := &fakeAdapter{name: "go", outputs: map[int]string{1: "11", 2: "22"}}
	var out bytes.Buffer
	r := &Runner{
		Root:     root,
		Paths:    p,
		Adapters: map[string]lang.Adapter{"go": adapter},
		Out:      &out,
		Err:      io.Discard,
		Expected: map[string]map[int]string{"go": {1: "11", 2: "22"}},
	}
	if _, err := r.Run(context.Background(), day.Target{Year: 2024, Day: 1}, []string{"go"}, true); err != nil {
		t.Fatal(err)
	}
	output := out.String()
	if strings.Contains(output, "saved ") || strings.Contains(output, "(match)") || strings.Contains(output, "(mismatch)") {
		t.Fatalf("example run should not show assertions:\n%s", output)
	}
	if !strings.Contains(output, "2024 day 01 (example)") {
		t.Fatalf("missing example header:\n%s", output)
	}
}

func TestRunReportKeepsOnlySuccessfulParts(t *testing.T) {
	root := t.TempDir()
	p := paths.New(root)
	if err := os.MkdirAll(filepath.Dir(p.InputFile(2024, 1)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p.InputFile(2024, 1), []byte("input\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	adapter := &fakeAdapter{name: "go", outputs: map[int]string{1: "11", 2: "22"}, failPart: 2}
	r := &Runner{
		Root:     root,
		Paths:    p,
		Adapters: map[string]lang.Adapter{"go": adapter},
		Out:      io.Discard,
		Err:      io.Discard,
	}
	report, err := r.Run(context.Background(), day.Target{Year: 2024, Day: 1}, []string{"go"}, false)
	if err == nil {
		t.Fatal("expected a run error")
	}
	if report.Results["go"][1] != "11" {
		t.Fatalf("unexpected report: %+v", report)
	}
	if _, ok := report.Results["go"][2]; ok {
		t.Fatalf("part 2 should not be saved: %+v", report)
	}
}
