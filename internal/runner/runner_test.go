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
	data, err := os.ReadFile(p.ExamplesFile(2024, 1))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"[part1]", "[part2]", "your-example-here", "your-example-answer-here"} {
		if !strings.Contains(string(data), want) {
			t.Fatalf("expected %q in seed:\n%s", want, data)
		}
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
	stderr    map[int]string
	timings   map[int]*lang.Timing
	durations map[int]time.Duration
	failPart  int
	// received records the input passed to each part.
	received map[int][]byte
	// runs records the RunOptions.Runs value passed to each part.
	runs map[int]int
	// command records the executable handed to the last Prepare or Scaffold.
	command string
}

func (f *fakeAdapter) Name() string { return f.name }

func (f *fakeAdapter) Tool() lang.Tool {
	return lang.Tool{Default: f.name, Candidates: []string{f.name}}
}

func (f *fakeAdapter) Init(context.Context, string, string) (lang.ScaffoldResult, error) {
	return lang.ScaffoldResult{}, nil
}

func (f *fakeAdapter) Scaffold(_ context.Context, _ string, _, _ int, command string) (lang.ScaffoldResult, error) {
	f.command = command
	return lang.ScaffoldResult{}, nil
}

func (f *fakeAdapter) Prepare(_ context.Context, _ string, _, _ int, command string) (lang.Prepared, error) {
	f.command = command
	return &fakePrepared{
		outputs:   f.outputs,
		stderr:    f.stderr,
		timings:   f.timings,
		durations: f.durations,
		failPart:  f.failPart,
		received:  f.received,
		runs:      f.runs,
	}, nil
}

func (f *fakeAdapter) WatchTargets(string, int, int) []string { return nil }

type fakePrepared struct {
	outputs   map[int]string
	stderr    map[int]string
	timings   map[int]*lang.Timing
	durations map[int]time.Duration
	failPart  int
	received  map[int][]byte
	runs      map[int]int
}

func (p *fakePrepared) RunPart(_ context.Context, part int, input []byte, out lang.RunOptions) (lang.RunResult, error) {
	if p.received != nil {
		p.received[part] = append([]byte(nil), input...)
	}
	if p.runs != nil {
		p.runs[part] = out.Runs
	}
	stdout, stderr := p.outputs[part], p.stderr[part]
	if out.Stdout != nil {
		_, _ = io.WriteString(out.Stdout, stdout)
	}
	if out.Stderr != nil {
		_, _ = io.WriteString(out.Stderr, stderr)
	}
	result := lang.RunResult{
		Stdout:   stdout,
		Stderr:   stderr,
		Timing:   p.timings[part],
		Duration: p.durations[part],
	}
	if part == p.failPart {
		return result, errors.New("boom")
	}
	return result, nil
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

func TestRunStreamsLogsAndKeepsAnswer(t *testing.T) {
	root := t.TempDir()
	p := paths.New(root)
	if err := os.MkdirAll(filepath.Dir(p.InputFile(2024, 1)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p.InputFile(2024, 1), []byte("input\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	adapter := &fakeAdapter{
		name: "go",
		outputs: map[int]string{
			1: "debug: loading input\ndebug: 42 rows\n11\n",
			2: "22\n\n",
		},
		stderr: map[int]string{
			1: "warning: this one is slow\n",
		},
	}
	var out, errOut bytes.Buffer
	r := &Runner{
		Root:     root,
		Paths:    p,
		Adapters: map[string]lang.Adapter{"go": adapter},
		Out:      &out,
		Err:      &errOut,
	}
	report, err := r.Run(context.Background(), day.Target{Year: 2024, Day: 1}, []string{"go"}, false)
	if err != nil {
		t.Fatal(err)
	}
	if report.Results["go"][1] != "11" || report.Results["go"][2] != "22" {
		t.Fatalf("only the final stdout line should be saved: %+v", report.Results)
	}
	for _, want := range []string{"debug: loading input", "debug: 42 rows", "part 1: 11"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("stdout is missing %q:\n%s", want, out.String())
		}
	}
	if strings.Contains(out.String(), "│ 11") {
		t.Fatalf("the answer was forwarded as a log:\n%s", out.String())
	}
	if !strings.Contains(errOut.String(), "warning: this one is slow") {
		t.Fatalf("stderr was not forwarded:\n%s", errOut.String())
	}
}

func TestRunPrintsLogsOnFailureWithoutDuplicatingStderr(t *testing.T) {
	root := t.TempDir()
	p := paths.New(root)
	if err := os.MkdirAll(filepath.Dir(p.InputFile(2024, 1)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p.InputFile(2024, 1), []byte("input\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	adapter := &fakeAdapter{
		name: "go",
		// A single stdout line is normally held back as the answer, so a
		// failure has to flush it instead of dropping it.
		outputs:  map[int]string{1: "debug: about to fail\n"},
		stderr:   map[int]string{1: "trace: boom\n"},
		failPart: 1,
	}
	var out, errOut bytes.Buffer
	r := &Runner{
		Root:     root,
		Paths:    p,
		Adapters: map[string]lang.Adapter{"go": adapter},
		Out:      &out,
		Err:      &errOut,
	}
	report, err := r.Run(context.Background(), day.Target{Year: 2024, Day: 1}, []string{"go"}, false)
	if err == nil {
		t.Fatal("expected the failing part to return an error")
	}
	if _, ok := report.Results["go"][1]; ok {
		t.Fatalf("a failed part must not be saved: %+v", report.Results)
	}
	if !strings.Contains(out.String(), "debug: about to fail") {
		t.Fatalf("stdout logs were lost on failure:\n%s", out.String())
	}
	if !strings.Contains(out.String(), "part 1: error") {
		t.Fatalf("missing the error line:\n%s", out.String())
	}
	if got := strings.Count(out.String()+errOut.String(), "trace: boom"); got != 1 {
		t.Fatalf("stderr appeared %d times, want once:\nstdout:\n%s\nstderr:\n%s", got, out.String(), errOut.String())
	}
}

func TestRunShowsTodoWithoutFailing(t *testing.T) {
	root := t.TempDir()
	p := paths.New(root)
	if err := os.MkdirAll(filepath.Dir(p.InputFile(2024, 1)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p.InputFile(2024, 1), []byte("input\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	adapter := &fakeAdapter{
		name:     "go",
		outputs:  map[int]string{1: "11"},
		stderr:   map[int]string{2: "part 2 not implemented\n"},
		failPart: 2,
	}
	var out, errOut bytes.Buffer
	r := &Runner{
		Root:     root,
		Paths:    p,
		Adapters: map[string]lang.Adapter{"go": adapter},
		Out:      &out,
		Err:      &errOut,
	}
	report, err := r.Run(context.Background(), day.Target{Year: 2024, Day: 1}, []string{"go"}, false)
	if err != nil {
		t.Fatalf("a todo part must not fail the run: %v", err)
	}
	if got := report.Results["go"][1]; got != "11" {
		t.Fatalf("part 1 = %q, want 11", got)
	}
	if !report.Todos["go"][2] {
		t.Fatalf("part 2 should be recorded as a todo: %+v", report.Todos)
	}
	if _, ok := report.Results["go"][2]; ok {
		t.Fatalf("a todo part must not be saved: %+v", report.Results)
	}
	for _, want := range []string{"part 2: todo", "waiting on your implementation in " + r.rel(p.GoSolutionFile(2024, 1))} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("stdout is missing %q:\n%s", want, out.String())
		}
	}
	if strings.Contains(out.String(), "part 2: error") {
		t.Fatalf("a todo part must not render as an error:\n%s", out.String())
	}
	if strings.Contains(errOut.String(), "not implemented") {
		t.Fatalf("the todo diagnostic must be suppressed:\n%s", errOut.String())
	}
}

func TestRunDropsTrailingEmptyInputLine(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		want  string
	}{
		{"single trailing newline", "a\nb\n", "a\nb"},
		{"blank final line", "a\nb\n\n", "a\nb"},
		{"crlf", "a\r\nb\r\n", "a\r\nb"},
		{"no trailing newline", "a\nb", "a\nb"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			p := paths.New(root)
			if err := os.MkdirAll(filepath.Dir(p.InputFile(2024, 1)), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p.InputFile(2024, 1), []byte(tc.input), 0o644); err != nil {
				t.Fatal(err)
			}
			received := make(map[int][]byte)
			adapter := &fakeAdapter{
				name:     "go",
				outputs:  map[int]string{1: "11", 2: "22"},
				received: received,
			}
			r := &Runner{
				Root:     root,
				Paths:    p,
				Adapters: map[string]lang.Adapter{"go": adapter},
				Out:      io.Discard,
				Err:      io.Discard,
			}
			if _, err := r.Run(context.Background(), day.Target{Year: 2024, Day: 1}, []string{"go"}, false); err != nil {
				t.Fatal(err)
			}
			if got := string(received[1]); got != tc.want {
				t.Fatalf("input = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestRunPassesConfiguredCommand(t *testing.T) {
	root := t.TempDir()
	p := paths.New(root)
	if err := os.MkdirAll(filepath.Dir(p.InputFile(2024, 1)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p.InputFile(2024, 1), []byte("input\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	adapter := &fakeAdapter{name: "js", outputs: map[int]string{1: "11", 2: "22"}}
	r := &Runner{
		Root:     root,
		Paths:    p,
		Adapters: map[string]lang.Adapter{"js": adapter},
		Commands: map[string]string{"js": "bun"},
		Out:      io.Discard,
		Err:      io.Discard,
	}
	if _, err := r.Run(context.Background(), day.Target{Year: 2024, Day: 1}, []string{"js"}, false); err != nil {
		t.Fatal(err)
	}
	if adapter.command != "bun" {
		t.Fatalf("got command %q, want bun", adapter.command)
	}
}

func TestScaffoldPassesConfiguredCommand(t *testing.T) {
	root := t.TempDir()
	p := paths.New(root)
	adapter := &fakeAdapter{name: "python"}
	r := &Runner{
		Root:     root,
		Paths:    p,
		Adapters: map[string]lang.Adapter{"python": adapter},
		Commands: map[string]string{"python": "python3.14"},
		Out:      io.Discard,
		Err:      io.Discard,
	}
	if err := r.Scaffold(context.Background(), day.Target{Year: 2024, Day: 1}, []string{"python"}); err != nil {
		t.Fatal(err)
	}
	if adapter.command != "python3.14" {
		t.Fatalf("got command %q, want python3.14", adapter.command)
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

func TestRunPassesTimingRuns(t *testing.T) {
	cases := []struct {
		name       string
		showTiming bool
		want       int
	}{
		{name: "without timing", want: 1},
		{name: "with timing", showTiming: true, want: lang.DefaultTimingRuns},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			p := paths.New(root)
			if err := os.MkdirAll(filepath.Dir(p.InputFile(2024, 1)), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p.InputFile(2024, 1), []byte("input\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			runs := make(map[int]int)
			adapter := &fakeAdapter{
				name:    "go",
				outputs: map[int]string{1: "11", 2: "22"},
				runs:    runs,
			}
			r := &Runner{
				Root:       root,
				Paths:      p,
				Adapters:   map[string]lang.Adapter{"go": adapter},
				Out:        io.Discard,
				Err:        io.Discard,
				ShowTiming: tc.showTiming,
			}
			if _, err := r.Run(context.Background(), day.Target{Year: 2024, Day: 1}, []string{"go"}, false); err != nil {
				t.Fatal(err)
			}
			for part := 1; part <= 2; part++ {
				if got := runs[part]; got != tc.want {
					t.Fatalf("part %d runs = %d, want %d", part, got, tc.want)
				}
			}
		})
	}
}

func TestRunDoesNotFallBackToWallClock(t *testing.T) {
	root := t.TempDir()
	p := paths.New(root)
	if err := os.MkdirAll(filepath.Dir(p.InputFile(2024, 1)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p.InputFile(2024, 1), []byte("input\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	adapter := &fakeAdapter{
		name:      "go",
		outputs:   map[int]string{1: "11", 2: "22"},
		durations: map[int]time.Duration{1: 123 * time.Millisecond, 2: 456 * time.Millisecond},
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
	for _, unwanted := range []string{"123ms", "456ms", "parse:"} {
		if strings.Contains(output, unwanted) {
			t.Fatalf("unexpected %q:\n%s", unwanted, output)
		}
	}
	if !strings.Contains(output, "part 1: 11") {
		t.Fatalf("missing answer line:\n%s", output)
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

func TestRunShowsSavedExampleAssertions(t *testing.T) {
	root := t.TempDir()
	p := paths.New(root)
	writeExamplesTOML(t, p, 2024, 1, `[part1]
examples = ["example one", "example two"]
answers = ["11", "99"]
`)
	adapter := &fakeAdapter{name: "go", outputs: map[int]string{1: "11", 2: "22"}}
	var out bytes.Buffer
	r := &Runner{
		Root:     root,
		Paths:    p,
		Adapters: map[string]lang.Adapter{"go": adapter},
		Out:      &out,
		Err:      io.Discard,
	}
	if _, err := r.Run(context.Background(), day.Target{Year: 2024, Day: 1}, []string{"go"}, true); err != nil {
		t.Fatal(err)
	}
	output := out.String()
	if !strings.Contains(output, "saved 11 == 11 (match)") {
		t.Fatalf("missing example match assertion:\n%s", output)
	}
	if !strings.Contains(output, "saved 99 != 11 (mismatch)") {
		t.Fatalf("missing example mismatch assertion:\n%s", output)
	}
	if !strings.Contains(output, "2024 day 01 (example: 01.examples.toml part 1 #1)") {
		t.Fatalf("missing example header:\n%s", output)
	}
	if strings.Contains(output, "part 2") {
		t.Fatalf("part 1 example should not run part 2:\n%s", output)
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
