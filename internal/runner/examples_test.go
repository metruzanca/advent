package runner

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/metruzanca/advent/internal/day"
	"github.com/metruzanca/advent/internal/lang"
	"github.com/metruzanca/advent/internal/paths"
)

func writeExampleFile(t *testing.T, p paths.Paths, year, day int, body string) {
	t.Helper()
	path := p.ExampleFile(year, day)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeExamplesTOML(t *testing.T, p paths.Paths, year, day int, body string) {
	t.Helper()
	path := p.ExamplesFile(year, day)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestExampleInputsPlainAndTOML(t *testing.T) {
	root := t.TempDir()
	p := paths.New(root)
	writeExampleFile(t, p, 2024, 1, "plain\n")
	writeExamplesTOML(t, p, 2024, 1, `examples = [
  "one",
  { input = """
multi
line
""", part1 = "6", part2 = "9" },
]`)
	r := &Runner{Root: root, Paths: p, Err: io.Discard}
	inputs, err := r.exampleInputs(day.Target{Year: 2024, Day: 1})
	if err != nil {
		t.Fatal(err)
	}
	want := []struct {
		index int
		label string
		data  string
	}{
		{0, "01.example.txt", "plain"},
		{1, "01.examples.toml #1", "one"},
		{2, "01.examples.toml #2", "multi\nline"},
	}
	if len(inputs) != len(want) {
		t.Fatalf("got %d inputs, want %d", len(inputs), len(want))
	}
	for i, expected := range want {
		if inputs[i].Index != expected.index || inputs[i].Label != expected.label || string(inputs[i].Data) != expected.data {
			t.Fatalf("input %d: got %+v, want %+v", i, inputs[i], expected)
		}
	}
	if got := inputs[2].Expected; got[1] != "6" || got[2] != "9" {
		t.Fatalf("unexpected expected answers: %+v", got)
	}
	if len(inputs[1].Expected) != 0 {
		t.Fatalf("string entry should have no answers: %+v", inputs[1].Expected)
	}
}

func TestExampleInputsSkipsEmptyPlainWhenTOMLExists(t *testing.T) {
	root := t.TempDir()
	p := paths.New(root)
	writeExampleFile(t, p, 2024, 1, "")
	writeExamplesTOML(t, p, 2024, 1, `examples = ["one"]`)
	var errOut bytes.Buffer
	r := &Runner{Root: root, Paths: p, Err: &errOut}
	inputs, err := r.exampleInputs(day.Target{Year: 2024, Day: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(inputs) != 1 || inputs[0].Index != 1 || string(inputs[0].Data) != "one" {
		t.Fatalf("unexpected inputs: %+v", inputs)
	}
	if !strings.Contains(errOut.String(), "skipping empty example input") {
		t.Fatalf("missing warning: %s", errOut.String())
	}
}

func TestExampleInputsErrors(t *testing.T) {
	tests := []struct {
		name  string
		plain *string
		toml  *string
		want  string
	}{
		{name: "missing files", want: "example input file does not exist"},
		{name: "empty plain", plain: ptrString(""), want: "example input is empty"},
		{name: "empty array", toml: ptrString(`examples = []`), want: "examples array is empty"},
		{name: "empty entry", toml: ptrString(`examples = ["ok", ""]`), want: "examples[2] is empty"},
		{name: "wrong type", toml: ptrString(`examples = "nope"`), want: "parse"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			p := paths.New(root)
			if test.plain != nil {
				writeExampleFile(t, p, 2024, 1, *test.plain)
			}
			if test.toml != nil {
				writeExamplesTOML(t, p, 2024, 1, *test.toml)
			}
			r := &Runner{Root: root, Paths: p, Err: io.Discard}
			if _, err := r.exampleInputs(day.Target{Year: 2024, Day: 1}); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("got %v, want error containing %q", err, test.want)
			}
		})
	}
}

func ptrString(value string) *string { return &value }

func TestRunRunsEveryExampleInOrder(t *testing.T) {
	root := t.TempDir()
	p := paths.New(root)
	writeExampleFile(t, p, 2024, 1, "plain\n")
	writeExamplesTOML(t, p, 2024, 1, `examples = ["first", { input = "second", part1 = "11" }]`)
	received := make(map[int][]byte)
	adapter := &fakeAdapter{name: "go", outputs: map[int]string{1: "11", 2: "22"}, received: received}
	var out bytes.Buffer
	r := &Runner{
		Root:     root,
		Paths:    p,
		Adapters: map[string]lang.Adapter{"go": adapter},
		Out:      &out,
		Err:      io.Discard,
	}
	report, err := r.Run(context.Background(), day.Target{Year: 2024, Day: 1}, []string{"go"}, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Examples) != 3 {
		t.Fatalf("got %d example reports, want 3", len(report.Examples))
	}
	for i, index := range []int{0, 1, 2} {
		if report.Examples[i].Index != index {
			t.Fatalf("example %d index: got %d, want %d", i, report.Examples[i].Index, index)
		}
	}
	if got := string(received[1]); got != "second" {
		t.Fatalf("last input: got %q, want second", got)
	}
	output := out.String()
	headers := []string{
		"2024 day 01 (example: 01.example.txt)",
		"2024 day 01 (example: 01.examples.toml #1)",
		"2024 day 01 (example: 01.examples.toml #2)",
	}
	last := -1
	for _, header := range headers {
		position := strings.Index(output, header)
		if position < 0 {
			t.Fatalf("missing header %q:\n%s", header, output)
		}
		if position < last {
			t.Fatalf("header %q is out of order:\n%s", header, output)
		}
		last = position
	}
	if strings.Count(output, "saved 11 == 11 (match)") != 1 {
		t.Fatalf("expected exactly one indexed assertion:\n%s", output)
	}
}

func TestUpdateExampleAnswers(t *testing.T) {
	root := t.TempDir()
	p := paths.New(root)
	writeExamplesTOML(t, p, 2024, 1, `examples = [
  "one",
  { input = """
multi
line
""", part2 = "old" },
]`)
	path := p.ExamplesFile(2024, 1)
	err := UpdateExampleAnswers(path, map[int]ExampleAnswers{
		1: {Part1: "6", Part2: "9"},
		2: {Part2: "new"},
	})
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, want := range []string{"part1 = '6'", "part2 = '9'", "part2 = 'new'", "'''\nmulti\nline\n'''"} {
		if !strings.Contains(text, want) {
			t.Fatalf("expected %q in:\n%s", want, text)
		}
	}
	entries, err := parseExamples(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Fatalf("got %d entries, want 2", len(entries))
	}
	if entries[0].Part1 != "6" || entries[0].Part2 != "9" {
		t.Fatalf("unexpected first entry: %+v", entries[0])
	}
	if entries[1].Input != "multi\nline\n" || entries[1].Part2 != "new" {
		t.Fatalf("unexpected second entry: %+v", entries[1])
	}
}

func TestEnsureExampleUsesTOMLWithoutCreatingPlain(t *testing.T) {
	root := t.TempDir()
	p := paths.New(root)
	writeExamplesTOML(t, p, 2024, 1, `examples = ["one"]`)
	var out bytes.Buffer
	r := &Runner{Root: root, Paths: p, Out: &out, Err: io.Discard}
	r.ensureExample(day.Target{Year: 2024, Day: 1})
	if _, err := os.Stat(p.ExampleFile(2024, 1)); !os.IsNotExist(err) {
		t.Fatalf("plain example should not be created, stat err = %v", err)
	}
	if !strings.Contains(out.String(), "01.examples.toml") {
		t.Fatalf("missing examples.toml status:\n%s", out.String())
	}
}
