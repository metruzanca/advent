package runner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/metruzanca/advent/internal/aoc"
	"github.com/metruzanca/advent/internal/day"
	"github.com/metruzanca/advent/internal/fsutil"
	"github.com/metruzanca/advent/internal/lang"
	"github.com/metruzanca/advent/internal/paths"
	"github.com/metruzanca/advent/internal/ui"
)

type Runner struct {
	Root     string
	Paths    paths.Paths
	Adapters map[string]lang.Adapter
	// Commands holds the configured executable for each language, keyed by
	// language name. Missing entries fall back to the adapter default.
	Commands map[string]string
	AOC      *aoc.Client
	Out      io.Writer
	Err      io.Writer
	UI       *ui.UI
	// Expected holds saved part results keyed by language. When set, run
	// prints an equality assertion for each part that has a saved value.
	Expected map[string]map[int]string
	// ExpectedTiming holds saved timings keyed by language.
	ExpectedTiming map[string]TimingExpectation
	ShowTiming     bool
}

type TimingExpectation struct {
	Parse    time.Duration
	HasParse bool
	Parts    map[int]time.Duration
}

// Report contains the successful part results from a run.
type Report struct {
	Results map[string]map[int]string
	Timings map[string]map[int]*lang.Timing
}

func New(root string, adapters map[string]lang.Adapter, commands map[string]string, aocClient *aoc.Client, u *ui.UI) *Runner {
	r := &Runner{
		Root:     root,
		Paths:    paths.New(root),
		Adapters: adapters,
		Commands: commands,
		AOC:      aocClient,
		UI:       u,
	}
	if u != nil {
		r.Out = u.Out
		r.Err = u.Err
	}
	return r
}

func (r *Runner) styleOut(style ui.Style, text string) string {
	if r.UI == nil {
		return text
	}
	return r.UI.StyleOut(style, text)
}

func (r *Runner) styleErr(style ui.Style, text string) string {
	if r.UI == nil {
		return text
	}
	return r.UI.StyleErr(style, text)
}

func (r *Runner) row(w io.Writer, label string, labelStyle ui.Style, status string, statusStyle ui.Style, detail string) {
	fmt.Fprintf(w, "  %s %s %s\n",
		r.styleOut(labelStyle, fmt.Sprintf("%-6s", label)),
		r.styleOut(statusStyle, fmt.Sprintf("%-8s", status)),
		detail,
	)
}

func (r *Runner) Scaffold(ctx context.Context, target day.Target, langs []string) error {
	fmt.Fprintln(r.Out, r.styleOut(ui.Header, target.String()))
	r.ensureInput(ctx, target)
	r.ensureExample(target)

	var errs []error
	for _, name := range langs {
		adapter, ok := r.Adapters[name]
		if !ok {
			errs = append(errs, fmt.Errorf("unknown language %q", name))
			continue
		}
		result, err := adapter.Scaffold(ctx, r.Root, target.Year, target.Day, r.Commands[name])
		if err != nil {
			errs = append(errs, fmt.Errorf("%s failed to scaffold", name))
			fmt.Fprintf(r.Err, "%s %s: %s\n", r.styleErr(ui.Warning, "warning:"), r.styleErr(ui.Language, name), stripANSI(err.Error()))
			continue
		}
		for _, path := range result.Created {
			if r.Paths.IsSupport(path) {
				continue
			}
			r.row(r.Out, name, ui.Language, "wrote", ui.Success, r.rel(path))
		}
		for _, path := range result.Skipped {
			if r.isDayFile(name, target, path) {
				r.row(r.Out, name, ui.Language, "kept", ui.Dim, r.rel(path))
			}
		}
	}
	return errors.Join(errs...)
}

func (r *Runner) ensureInput(ctx context.Context, target day.Target) {
	path := r.Paths.InputFile(target.Year, target.Day)
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		fmt.Fprintf(r.Err, "%s read %s: %v\n", r.styleErr(ui.Warning, "warning:"), r.rel(path), err)
		return
	}
	if err == nil && len(data) > 0 {
		r.row(r.Out, "input", ui.Bold, "using", ui.Dim, r.rel(path))
		return
	}
	if os.IsNotExist(err) {
		if err := fsutil.WriteAtomic(path, nil, 0o644); err != nil {
			fmt.Fprintf(r.Err, "%s create %s: %v\n", r.styleErr(ui.Warning, "warning:"), r.rel(path), err)
			return
		}
		r.row(r.Out, "input", ui.Bold, "created", ui.Success, r.rel(path))
	} else {
		r.row(r.Out, "input", ui.Bold, "empty", ui.Warning, r.rel(path))
	}

	if r.AOC == nil || r.AOC.Session == "" {
		r.row(r.Out, "input", ui.Bold, "skipped", ui.Warning, "input download (AOC_SESSION is not set)")
		return
	}
	body, err := r.AOC.FetchInput(ctx, target.Year, target.Day)
	if err != nil {
		fmt.Fprintf(r.Err, "%s could not download input: %v\n", r.styleErr(ui.Warning, "warning:"), err)
		return
	}
	if err := fsutil.WriteAtomic(path, body, 0o644); err != nil {
		fmt.Fprintf(r.Err, "%s write %s: %v\n", r.styleErr(ui.Warning, "warning:"), r.rel(path), err)
		return
	}
	r.row(r.Out, "input", ui.Bold, "fetched", ui.Success, r.rel(path))
}

func (r *Runner) ensureExample(target day.Target) {
	path := r.Paths.ExampleFile(target.Year, target.Day)
	if _, err := os.Stat(path); err == nil {
		r.row(r.Out, "example", ui.Bold, "using", ui.Dim, r.rel(path))
		return
	} else if !os.IsNotExist(err) {
		fmt.Fprintf(r.Err, "%s stat %s: %v\n", r.styleErr(ui.Warning, "warning:"), r.rel(path), err)
		return
	}
	if err := fsutil.WriteAtomic(path, nil, 0o644); err != nil {
		fmt.Fprintf(r.Err, "%s create %s: %v\n", r.styleErr(ui.Warning, "warning:"), r.rel(path), err)
		return
	}
	r.row(r.Out, "example", ui.Bold, "created", ui.Success, r.rel(path))
}

func (r *Runner) Run(ctx context.Context, target day.Target, langs []string, example bool) (Report, error) {
	report := Report{
		Results: make(map[string]map[int]string),
		Timings: make(map[string]map[int]*lang.Timing),
	}
	inputPath := r.Paths.InputFile(target.Year, target.Day)
	kind := "input"
	if example {
		inputPath = r.Paths.ExampleFile(target.Year, target.Day)
		kind = "example input"
	}
	data, err := os.ReadFile(inputPath)
	if err != nil {
		if os.IsNotExist(err) {
			return report, fmt.Errorf("%s file does not exist: %s (run `advent new --year %d --day %d`)", kind, r.rel(inputPath), target.Year, target.Day)
		}
		return report, fmt.Errorf("read %s: %w", r.rel(inputPath), err)
	}
	data = trimTrailingNewlines(data)
	if len(data) == 0 {
		if example {
			return report, fmt.Errorf("example input is empty: %s", r.rel(inputPath))
		}
		return report, fmt.Errorf("input is empty: %s\nSet AOC_SESSION and run `advent new --year %d --day %d`, or paste your puzzle input", r.rel(inputPath), target.Year, target.Day)
	}

	header := target.String()
	if example {
		header += " (example)"
	}
	fmt.Fprintln(r.Out, r.styleOut(ui.Header, header))
	var errs []error
	for _, name := range langs {
		if ctx.Err() != nil {
			return report, ctx.Err()
		}
		adapter, ok := r.Adapters[name]
		if !ok {
			errs = append(errs, fmt.Errorf("unknown language %q", name))
			continue
		}
		var expected map[int]string
		var expectedTiming *TimingExpectation
		expected = r.Expected[name]
		if !example && r.ShowTiming {
			if saved, ok := r.ExpectedTiming[name]; ok {
				expectedTiming = &saved
			}
		}
		parts, timings, runErr := r.runLanguage(ctx, adapter, r.Commands[name], target, data, expected, expectedTiming)
		if len(parts) > 0 {
			report.Results[name] = parts
		}
		if len(timings) > 0 {
			report.Timings[name] = timings
		}
		if runErr != nil {
			errs = append(errs, fmt.Errorf("%s: %w", name, runErr))
		}
	}
	return report, errors.Join(errs...)
}

func (r *Runner) runLanguage(ctx context.Context, adapter lang.Adapter, command string, target day.Target, input []byte, expected map[int]string, expectedTiming *TimingExpectation) (parts map[int]string, timings map[int]*lang.Timing, err error) {
	prepared, err := adapter.Prepare(ctx, r.Root, target.Year, target.Day, command)
	if err != nil {
		fmt.Fprintf(r.Out, "%s %s\n", r.styleOut(ui.Language, fmt.Sprintf("%-6s", adapter.Name())), r.styleOut(ui.Error, "error"))
		r.printIndented(err.Error())
		return nil, nil, errors.New("failed to prepare")
	}
	defer func() {
		if closeErr := prepared.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}()

	fmt.Fprintln(r.Out, r.styleOut(ui.Language, fmt.Sprintf("%-6s", adapter.Name())))
	parts = make(map[int]string, 2)
	timings = make(map[int]*lang.Timing, 2)
	parseShown := false
	runs := 1
	if r.ShowTiming {
		runs = lang.DefaultTimingRuns
	}
	var failures int
	for part := 1; part <= 2; part++ {
		stdoutLog := newAnswerStream(r.UI, r.Out)
		stderrLog := newStderrStream(r.UI, r.Err)
		result, runErr := prepared.RunPart(ctx, part, input, lang.RunOptions{
			Stdout: stdoutLog,
			Stderr: stderrLog,
			Runs:   runs,
		})
		var streamErr error
		if runErr != nil {
			// A failed part has no answer, so show everything it printed.
			streamErr = stdoutLog.Flush()
		} else {
			streamErr = stdoutLog.Close()
		}
		if err := stderrLog.Close(); err != nil && streamErr == nil {
			streamErr = err
		}
		if runErr == nil {
			runErr = streamErr
		}
		if runErr != nil {
			fmt.Fprintf(r.Out, "  %s %s\n", r.styleOut(ui.Bold, fmt.Sprintf("part %d:", part)), r.styleOut(ui.Error, "error"))
			// Solution stderr was already forwarded as it was produced, so only
			// repeat the message when the user has not seen it.
			if !stderrLog.Wrote() {
				r.printIndented(runErr.Error())
			}
			failures++
			continue
		}
		answer := answerLine(result.Stdout)
		if answer == "" {
			fmt.Fprintf(r.Out, "  %s %s\n", r.styleOut(ui.Bold, fmt.Sprintf("part %d:", part)), r.styleOut(ui.Warning, "(no output)"))
			failures++
			continue
		}
		parts[part] = answer

		timing := result.Timing
		if timing != nil {
			timings[part] = timing
		}

		if r.ShowTiming && timing != nil && timing.HasParse && !parseShown {
			fmt.Fprintf(r.Out, "  %s %s\n",
				r.styleOut(ui.Bold, "parse:"),
				r.styleOut(ui.Dim, formatDuration(timing.Parse)),
			)
			if expectedTiming != nil && expectedTiming.HasParse {
				r.printTimingComparison(expectedTiming.Parse, timing.Parse)
			}
			parseShown = true
		}

		if r.ShowTiming && timing != nil {
			fmt.Fprintf(r.Out, "  %s %s %s\n",
				r.styleOut(ui.Bold, fmt.Sprintf("part %d:", part)),
				answer,
				r.styleOut(ui.Dim, "("+formatDuration(timing.Solve)+")"),
			)
		} else {
			fmt.Fprintf(r.Out, "  %s %s\n",
				r.styleOut(ui.Bold, fmt.Sprintf("part %d:", part)),
				answer,
			)
		}

		if saved, ok := expected[part]; ok {
			r.printAssertion(saved, answer)
		}
		if r.ShowTiming && timing != nil && expectedTiming != nil {
			if saved, ok := expectedTiming.Parts[part]; ok {
				r.printTimingComparison(saved, timing.Solve)
			}
		}
	}
	if failures > 0 {
		return parts, timings, fmt.Errorf("%d part(s) failed", failures)
	}
	return parts, timings, nil
}

func (r *Runner) printAssertion(saved, actual string) {
	if saved == actual {
		fmt.Fprintf(r.Out, "    saved %s == %s %s\n", saved, actual, r.styleOut(ui.Success, "(match)"))
		return
	}
	fmt.Fprintf(r.Out, "    saved %s != %s %s\n", saved, actual, r.styleOut(ui.Error, "(mismatch)"))
}

func (r *Runner) printTimingComparison(saved, current time.Duration) {
	if saved <= 0 {
		return
	}
	diff := current - saved
	style := ui.Dim
	verdict := "same"
	switch {
	case diff < 0:
		style = ui.Success
		verdict = "faster by " + formatDuration(-diff)
	case diff > 0:
		style = ui.Error
		verdict = "slower by " + formatDuration(diff)
	}
	fmt.Fprintf(r.Out, "    %s saved %s -> %s %s\n",
		r.styleOut(ui.Bold, "time:"),
		formatDuration(saved),
		formatDuration(current),
		r.styleOut(style, "("+verdict+")"),
	)
}

var ansiPattern = regexp.MustCompile(`\x1b\[[0-9;]*[A-Za-z]`)

func stripANSI(message string) string {
	return ansiPattern.ReplaceAllString(message, "")
}

// answerLine returns the last non-empty line of stdout. Solutions may print
// debug output before the answer, but the answer must be the final line.
func answerLine(stdout string) string {
	trimmed := strings.TrimSpace(stdout)
	if trimmed == "" {
		return ""
	}
	lines := strings.Split(trimmed, "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}

// trimTrailingNewlines drops the empty final line so solutions that split the
// input do not see a trailing empty element.
func trimTrailingNewlines(input []byte) []byte {
	return bytes.TrimRight(input, "\r\n")
}

func (r *Runner) printIndented(message string) {
	message = stripANSI(message)
	for _, line := range strings.Split(strings.TrimRight(message, "\n"), "\n") {
		fmt.Fprintf(r.Out, "        %s\n", line)
	}
}

func (r *Runner) rel(path string) string {
	rel, err := filepath.Rel(r.Root, path)
	if err != nil {
		return path
	}
	return rel
}

func (r *Runner) isDayFile(name string, target day.Target, path string) bool {
	p := r.Paths
	switch name {
	case "go":
		return path == p.GoSolutionFile(target.Year, target.Day)
	case "gleam":
		return path == p.GleamDayFile(target.Year, target.Day)
	case "js":
		return path == p.JSDayFile(target.Year, target.Day)
	case "cs":
		return path == p.CsDayFile(target.Year, target.Day)
	case "python":
		return path == p.PyDayFile(target.Year, target.Day)
	default:
		return false
	}
}

func formatDuration(d time.Duration) string {
	switch {
	case d < time.Microsecond:
		return d.String()
	case d < time.Millisecond:
		return d.Round(time.Nanosecond).String()
	case d < time.Second:
		return d.Round(time.Microsecond).String()
	default:
		return d.Round(time.Millisecond).String()
	}
}
