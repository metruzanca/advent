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

func TestExampleInputsPartTables(t *testing.T) {
	root := t.TempDir()
	p := paths.New(root)
	writeExamplesTOML(t, p, 2024, 1, `[part1]
examples = [
  "one",
  """
multi
line
""",
]
answers = ["6", "9"]

[part2]
examples = ["two"]
answers = ["10"]
`)
	r := &Runner{Root: root, Paths: p, Err: io.Discard}
	inputs, err := r.exampleInputs(day.Target{Year: 2024, Day: 1})
	if err != nil {
		t.Fatal(err)
	}
	want := []struct {
		part   int
		index  int
		label  string
		data   string
		answer string
	}{
		{1, 1, "01.examples.toml part 1 #1", "one", "6"},
		{1, 2, "01.examples.toml part 1 #2", "multi\nline", "9"},
		{2, 1, "01.examples.toml part 2 #1", "two", "10"},
	}
	if len(inputs) != len(want) {
		t.Fatalf("got %d inputs, want %d", len(inputs), len(want))
	}
	for i, expected := range want {
		got := inputs[i]
		if got.Part != expected.part || got.Index != expected.index || got.Label != expected.label ||
			string(got.Data) != expected.data || got.Answer != expected.answer {
			t.Fatalf("input %d: got %+v, want %+v", i, got, expected)
		}
	}
}

func TestExampleInputsErrors(t *testing.T) {
	tests := []struct {
		name string
		body *string
		want string
	}{
		{name: "missing file", want: "does not exist"},
		{name: "empty file", body: ptrString(""), want: "no part1 or part2"},
		{name: "unknown table", body: ptrString("[part3]\nexamples = []\nanswers = []\n"), want: "unknown table"},
		{name: "missing answers", body: ptrString("[part1]\nexamples = [\"x\"]\n"), want: "answers is required"},
		{name: "missing examples", body: ptrString("[part1]\nanswers = [\"x\"]\n"), want: "examples is required"},
		{name: "length mismatch", body: ptrString("[part1]\nexamples = [\"x\", \"y\"]\nanswers = [\"1\"]\n"), want: "same length"},
		{name: "empty example", body: ptrString("[part1]\nexamples = [\"\"]\nanswers = [\"1\"]\n"), want: "is empty"},
		{name: "unknown key", body: ptrString("[part1]\nexamples = []\nanswers = []\nextra = 1\n"), want: "unknown key"},
		{name: "no examples", body: ptrString("[part1]\nexamples = []\nanswers = []\n"), want: "no examples found"},
		{name: "wrong type", body: ptrString("[part1]\nexamples = \"x\"\nanswers = []\n"), want: "must be an array of strings"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			p := paths.New(root)
			if test.body != nil {
				writeExamplesTOML(t, p, 2024, 1, *test.body)
			}
			r := &Runner{Root: root, Paths: p, Err: io.Discard}
			if _, err := r.exampleInputs(day.Target{Year: 2024, Day: 1}); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("got %v, want error containing %q", err, test.want)
			}
		})
	}
}

func ptrString(value string) *string { return &value }

func TestRunRunsExamplesInPartOrder(t *testing.T) {
	root := t.TempDir()
	p := paths.New(root)
	writeExamplesTOML(t, p, 2024, 1, `[part1]
examples = ["first", "second"]
answers = ["11", "11"]

[part2]
examples = ["third"]
answers = ["22"]
`)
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
	wantParts := []int{1, 1, 2}
	wantIndexes := []int{1, 2, 1}
	for i := range report.Examples {
		if report.Examples[i].Part != wantParts[i] || report.Examples[i].Index != wantIndexes[i] {
			t.Fatalf("example %d: got part %d index %d, want part %d index %d", i,
				report.Examples[i].Part, report.Examples[i].Index, wantParts[i], wantIndexes[i])
		}
	}
	output := out.String()
	headers := []string{
		"2024 day 01 (example: 01.examples.toml part 1 #1)",
		"2024 day 01 (example: 01.examples.toml part 1 #2)",
		"2024 day 01 (example: 01.examples.toml part 2 #1)",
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
	if strings.Count(output, "part 1: 11") != 2 {
		t.Fatalf("expected two part 1 runs:\n%s", output)
	}
	if strings.Count(output, "part 2: 22") != 1 || strings.Count(output, "part 2:") != 1 {
		t.Fatalf("expected one part 2 run:\n%s", output)
	}
	if got := string(received[1]); got != "second" {
		t.Fatalf("last part 1 input: got %q, want second", got)
	}
	if got := string(received[2]); got != "third" {
		t.Fatalf("last part 2 input: got %q, want third", got)
	}
}

func TestUpdateExampleAnswers(t *testing.T) {
	root := t.TempDir()
	p := paths.New(root)
	writeExamplesTOML(t, p, 2024, 1, `[part1]
examples = [
  "one",
  """
multi
line
""",
]
answers = ["", ""]

[part2]
examples = ["two"]
answers = ["old"]
`)
	path := p.ExamplesFile(2024, 1)
	err := UpdateExampleAnswers(path, map[int]map[int]string{
		1: {1: "6", 2: "9"},
		2: {1: "new"},
	})
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, want := range []string{"'''\nmulti\nline\n'''", "answers = [\n  '6',\n  '9',\n]", "answers = [\n  'new',\n]"} {
		if !strings.Contains(text, want) {
			t.Fatalf("expected %q in:\n%s", want, text)
		}
	}
	doc, err := parseExampleDocument(data)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Part1 == nil || doc.Part2 == nil {
		t.Fatalf("missing parts: %+v", doc)
	}
	if len(doc.Part1.Answers) != 2 || doc.Part1.Answers[0] != "6" || doc.Part1.Answers[1] != "9" {
		t.Fatalf("unexpected part 1 answers: %+v", doc.Part1.Answers)
	}
	if len(doc.Part2.Answers) != 1 || doc.Part2.Answers[0] != "new" {
		t.Fatalf("unexpected part 2 answers: %+v", doc.Part2.Answers)
	}
}

func TestScaffoldRecreatesMissingExamples(t *testing.T) {
	root := t.TempDir()
	p := paths.New(root)
	var out bytes.Buffer
	r := &Runner{
		Root:     root,
		Paths:    p,
		Adapters: map[string]lang.Adapter{"go": &fakeAdapter{name: "go"}},
		Out:      &out,
		Err:      io.Discard,
	}
	target := day.Target{Year: 2024, Day: 1}
	if err := r.Scaffold(context.Background(), target, []string{"go"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p.ExamplesFile(2024, 1)); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(p.ExamplesFile(2024, 1)); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := r.Scaffold(context.Background(), target, []string{"go"}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(p.ExamplesFile(2024, 1))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "your-example-here") {
		t.Fatalf("missing seed after recreation:\n%s", data)
	}
	if !strings.Contains(out.String(), "created") {
		t.Fatalf("missing created status:\n%s", out.String())
	}
}
