package runner

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml/v2"

	"github.com/metruzanca/advent/internal/day"
	"github.com/metruzanca/advent/internal/fsutil"
	"github.com/metruzanca/advent/internal/ui"
)

// exampleInput is one complete example input. Index 0 is the plain
// <day>.example.txt file; entries from <day>.examples.toml use their 1-based
// position in the examples array.
type exampleInput struct {
	Index    int
	Label    string
	Data     []byte
	Expected map[int]string
}

// exampleEntry is one entry in an examples.toml file. A plain string entry has
// no expected answers.
type exampleEntry struct {
	Input string
	Part1 string
	Part2 string
}

// ExampleAnswers holds the answers for one examples.toml entry.
type ExampleAnswers struct {
	Part1 string
	Part2 string
}

// exampleInputs loads the plain example file and every entry in the optional
// examples.toml file. The plain file runs first when it has content.
func (r *Runner) exampleInputs(target day.Target) ([]exampleInput, error) {
	plainPath := r.Paths.ExampleFile(target.Year, target.Day)
	tomlPath := r.Paths.ExamplesFile(target.Year, target.Day)

	plainData, plainErr := os.ReadFile(plainPath)
	if plainErr != nil && !os.IsNotExist(plainErr) {
		return nil, fmt.Errorf("read %s: %w", r.rel(plainPath), plainErr)
	}
	plainData = trimTrailingNewlines(plainData)

	tomlData, tomlErr := os.ReadFile(tomlPath)
	if tomlErr != nil && !os.IsNotExist(tomlErr) {
		return nil, fmt.Errorf("read %s: %w", r.rel(tomlPath), tomlErr)
	}

	var inputs []exampleInput
	if len(plainData) > 0 {
		inputs = append(inputs, exampleInput{
			Index: 0,
			Label: filepath.Base(plainPath),
			Data:  plainData,
		})
	}

	if tomlErr == nil {
		examples, err := parseExamples(tomlData)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", r.rel(tomlPath), err)
		}
		if len(plainData) == 0 && plainErr == nil {
			fmt.Fprintf(r.warnWriter(), "%s skipping empty example input: %s\n",
				r.styleErr(ui.Warning, "warning:"), r.rel(plainPath))
		}
		for i, example := range examples {
			data := trimTrailingNewlines([]byte(example.Input))
			if len(data) == 0 {
				return nil, fmt.Errorf("%s: examples[%d] is empty", r.rel(tomlPath), i+1)
			}
			expected := make(map[int]string, 2)
			if example.Part1 != "" {
				expected[1] = example.Part1
			}
			if example.Part2 != "" {
				expected[2] = example.Part2
			}
			inputs = append(inputs, exampleInput{
				Index:    i + 1,
				Label:    fmt.Sprintf("%s #%d", filepath.Base(tomlPath), i+1),
				Data:     data,
				Expected: expected,
			})
		}
	}

	if len(inputs) > 0 {
		return inputs, nil
	}
	if plainErr == nil {
		return nil, fmt.Errorf("example input is empty: %s", r.rel(plainPath))
	}
	return nil, fmt.Errorf("example input file does not exist: %s (create it or %s)",
		r.rel(plainPath), r.rel(tomlPath))
}

func parseExamples(data []byte) ([]exampleEntry, error) {
	var raw map[string]any
	if err := toml.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	for key := range raw {
		if key != "examples" {
			return nil, fmt.Errorf("unknown key %q (expected only examples)", key)
		}
	}
	value, ok := raw["examples"]
	if !ok {
		return nil, errors.New("missing examples array")
	}
	items, ok := value.([]any)
	if !ok {
		return nil, errors.New("examples must be an array")
	}
	if len(items) == 0 {
		return nil, errors.New("examples array is empty")
	}
	entries := make([]exampleEntry, 0, len(items))
	for i, item := range items {
		switch value := item.(type) {
		case string:
			entries = append(entries, exampleEntry{Input: value})
		case map[string]any:
			entry := exampleEntry{}
			for key, field := range value {
				switch key {
				case "input":
					text, ok := field.(string)
					if !ok {
						return nil, fmt.Errorf("examples[%d].input must be a string", i+1)
					}
					entry.Input = text
				case "part1", "part2":
					text, ok := field.(string)
					if !ok {
						return nil, fmt.Errorf("examples[%d].%s must be a string", i+1, key)
					}
					if key == "part1" {
						entry.Part1 = text
					} else {
						entry.Part2 = text
					}
				default:
					return nil, fmt.Errorf("examples[%d] has unknown key %q", i+1, key)
				}
			}
			if entry.Input == "" {
				return nil, fmt.Errorf("examples[%d].input is required", i+1)
			}
			entries = append(entries, entry)
		default:
			return nil, fmt.Errorf("examples[%d] must be a string or a table", i+1)
		}
	}
	return entries, nil
}

func exampleExpectations(langs []string, plainExpected map[string]map[int]string, input exampleInput) map[string]map[int]string {
	if input.Index == 0 {
		return plainExpected
	}
	if len(input.Expected) == 0 {
		return nil
	}
	out := make(map[string]map[int]string, len(langs))
	for _, lang := range langs {
		parts := make(map[int]string, len(input.Expected))
		for part, answer := range input.Expected {
			parts[part] = answer
		}
		out[lang] = parts
	}
	return out
}

// UpdateExampleAnswers writes answers back to an examples.toml file. Indexes
// are 1-based positions in the file. Existing answers are kept when the new
// value is empty.
func UpdateExampleAnswers(path string, answers map[int]ExampleAnswers) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	entries, err := parseExamples(data)
	if err != nil {
		return err
	}
	for index, answer := range answers {
		position := index - 1
		if position < 0 || position >= len(entries) {
			return fmt.Errorf("examples.toml has no example %d", index)
		}
		if answer.Part1 != "" {
			entries[position].Part1 = answer.Part1
		}
		if answer.Part2 != "" {
			entries[position].Part2 = answer.Part2
		}
	}
	encoded, err := marshalExamples(entries)
	if err != nil {
		return err
	}
	return fsutil.WriteAtomic(path, encoded, 0o644)
}

func marshalExamples(entries []exampleEntry) ([]byte, error) {
	var buf strings.Builder
	buf.WriteString("examples = [\n")
	for _, entry := range entries {
		input, err := formatExampleInput(entry.Input)
		if err != nil {
			return nil, err
		}
		buf.WriteString("  ")
		if entry.Part1 == "" && entry.Part2 == "" {
			buf.WriteString(input)
		} else {
			buf.WriteString("{ input = ")
			buf.WriteString(input)
			for _, field := range []struct{ key, value string }{
				{"part1", entry.Part1},
				{"part2", entry.Part2},
			} {
				if field.value == "" {
					continue
				}
				quoted, err := tomlQuote(field.value)
				if err != nil {
					return nil, err
				}
				buf.WriteString(", ")
				buf.WriteString(field.key)
				buf.WriteString(" = ")
				buf.WriteString(quoted)
			}
			buf.WriteString(" }")
		}
		buf.WriteString(",\n")
	}
	buf.WriteString("]\n")
	return []byte(buf.String()), nil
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

func (r *Runner) warnWriter() io.Writer {
	if r.Err != nil {
		return r.Err
	}
	return io.Discard
}
