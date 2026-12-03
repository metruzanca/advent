package runner

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml/v2"

	"github.com/metruzanca/advent/internal/day"
	"github.com/metruzanca/advent/internal/fsutil"
)

const defaultExamplesTOML = `[part1]
examples = ["your-example-here"]
answers = ["your-example-answer-here"]

[part2]
examples = ["your-example-here"]
answers = ["your-example-answer-here"]
`

// exampleInput is one example to run against a single part.
type exampleInput struct {
	Part   int
	Index  int
	Label  string
	Data   []byte
	Answer string
}

// exampleSection is one part table in an examples.toml file.
type exampleSection struct {
	Examples []string
	Answers  []string
}

// exampleDocument is the parsed contents of an examples.toml file. A missing
// part table is nil.
type exampleDocument struct {
	Part1 *exampleSection
	Part2 *exampleSection
}

func (d *exampleDocument) section(part int) *exampleSection {
	switch part {
	case 1:
		return d.Part1
	case 2:
		return d.Part2
	default:
		return nil
	}
}

// exampleInputs loads and validates the day's examples.toml file.
func (r *Runner) exampleInputs(target day.Target) ([]exampleInput, error) {
	path := r.Paths.ExamplesFile(target.Year, target.Day)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("example input file does not exist: %s (run `advent new --year %d --day %d`)", r.rel(path), target.Year, target.Day)
		}
		return nil, fmt.Errorf("read %s: %w", r.rel(path), err)
	}
	doc, err := parseExampleDocument(data)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", r.rel(path), err)
	}
	inputs, err := doc.inputs(filepath.Base(path))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", r.rel(path), err)
	}
	return inputs, nil
}

func parseExampleDocument(data []byte) (*exampleDocument, error) {
	var raw map[string]any
	if err := toml.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	doc := &exampleDocument{}
	for key, value := range raw {
		table, ok := value.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("%s must be a table", key)
		}
		section, err := parseExampleSection(key, table)
		if err != nil {
			return nil, err
		}
		switch key {
		case "part1":
			doc.Part1 = section
		case "part2":
			doc.Part2 = section
		default:
			return nil, fmt.Errorf("unknown table %q (expected part1 or part2)", key)
		}
	}
	if doc.Part1 == nil && doc.Part2 == nil {
		return nil, errors.New("no part1 or part2 table")
	}
	return doc, nil
}

func parseExampleSection(part string, table map[string]any) (*exampleSection, error) {
	section := &exampleSection{}
	for key, value := range table {
		switch key {
		case "examples":
			items, err := stringArray(part, key, value)
			if err != nil {
				return nil, err
			}
			section.Examples = items
		case "answers":
			items, err := stringArray(part, key, value)
			if err != nil {
				return nil, err
			}
			section.Answers = items
		default:
			return nil, fmt.Errorf("%s has unknown key %q (expected examples or answers)", part, key)
		}
	}
	if section.Examples == nil {
		return nil, fmt.Errorf("%s.examples is required", part)
	}
	if section.Answers == nil {
		return nil, fmt.Errorf("%s.answers is required", part)
	}
	if len(section.Examples) != len(section.Answers) {
		return nil, fmt.Errorf("%s has %d examples but %d answers; arrays must have the same length", part, len(section.Examples), len(section.Answers))
	}
	return section, nil
}

func stringArray(part, key string, value any) ([]string, error) {
	items, ok := value.([]any)
	if !ok {
		return nil, fmt.Errorf("%s.%s must be an array of strings", part, key)
	}
	out := make([]string, 0, len(items))
	for i, item := range items {
		text, ok := item.(string)
		if !ok {
			return nil, fmt.Errorf("%s.%s[%d] must be a string", part, key, i+1)
		}
		out = append(out, text)
	}
	return out, nil
}

func (d *exampleDocument) inputs(label string) ([]exampleInput, error) {
	var inputs []exampleInput
	for _, part := range []int{1, 2} {
		section := d.section(part)
		if section == nil {
			continue
		}
		for i, example := range section.Examples {
			data := trimTrailingNewlines([]byte(example))
			if len(data) == 0 {
				return nil, fmt.Errorf("part%d.examples[%d] is empty", part, i+1)
			}
			inputs = append(inputs, exampleInput{
				Part:   part,
				Index:  i + 1,
				Label:  fmt.Sprintf("%s part %d #%d", label, part, i+1),
				Data:   data,
				Answer: section.Answers[i],
			})
		}
	}
	if len(inputs) == 0 {
		return nil, errors.New("no examples found")
	}
	return inputs, nil
}

func exampleExpectations(langs []string, input exampleInput) map[string]map[int]string {
	if input.Answer == "" {
		return nil
	}
	out := make(map[string]map[int]string, len(langs))
	for _, lang := range langs {
		out[lang] = map[int]string{input.Part: input.Answer}
	}
	return out
}

// UpdateExampleAnswers writes answers back to an examples.toml file. The outer
// map is keyed by part, the inner map by 1-based example index.
func UpdateExampleAnswers(path string, answers map[int]map[int]string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	doc, err := parseExampleDocument(data)
	if err != nil {
		return err
	}
	for part, byIndex := range answers {
		section := doc.section(part)
		if section == nil {
			return fmt.Errorf("examples.toml has no part%d table", part)
		}
		for index, answer := range byIndex {
			if index < 1 || index > len(section.Answers) {
				return fmt.Errorf("part%d has no example %d", part, index)
			}
			if answer != "" {
				section.Answers[index-1] = answer
			}
		}
	}
	encoded, err := marshalExamples(doc)
	if err != nil {
		return err
	}
	return fsutil.WriteAtomic(path, encoded, 0o644)
}

func marshalExamples(doc *exampleDocument) ([]byte, error) {
	var buf strings.Builder
	for _, part := range []int{1, 2} {
		section := doc.section(part)
		if section == nil {
			continue
		}
		if buf.Len() > 0 {
			buf.WriteString("\n")
		}
		fmt.Fprintf(&buf, "[part%d]\n", part)
		if err := writeStringArray(&buf, "examples", section.Examples, true); err != nil {
			return nil, err
		}
		if err := writeStringArray(&buf, "answers", section.Answers, false); err != nil {
			return nil, err
		}
	}
	return []byte(buf.String()), nil
}

func writeStringArray(buf *strings.Builder, key string, values []string, multiline bool) error {
	if len(values) == 0 {
		buf.WriteString(key)
		buf.WriteString(" = []\n")
		return nil
	}
	buf.WriteString(key)
	buf.WriteString(" = [\n")
	for _, value := range values {
		buf.WriteString("  ")
		var (
			quoted string
			err    error
		)
		if multiline {
			quoted, err = formatExampleInput(value)
		} else {
			quoted, err = tomlQuote(value)
		}
		if err != nil {
			return err
		}
		buf.WriteString(quoted)
		buf.WriteString(",\n")
	}
	buf.WriteString("]\n")
	return nil
}

// formatExampleInput prefers a multiline literal string when the input spans
// lines, so saved files stay readable. Inputs containing the literal
// delimiter fall back to a regular TOML string.
func formatExampleInput(value string) (string, error) {
	if strings.Contains(value, "\n") && !strings.Contains(value, "'''") {
		return "'''\n" + value + "'''", nil
	}
	return tomlQuote(value)
}

func tomlQuote(value string) (string, error) {
	data, err := toml.Marshal(map[string]string{"v": value})
	if err != nil {
		return "", err
	}
	line := strings.TrimSpace(string(data))
	quoted := strings.TrimPrefix(line, "v = ")
	if quoted == line {
		return "", fmt.Errorf("could not encode TOML string %q", value)
	}
	return quoted, nil
}
