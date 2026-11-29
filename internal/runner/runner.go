package runner

import (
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
)

type Runner struct {
	Root     string
	Paths    paths.Paths
	Adapters map[string]lang.Adapter
	AOC      *aoc.Client
	Out      io.Writer
	Err      io.Writer
}

// Report contains the successful part results from a run.
type Report struct {
	Results map[string]map[int]string
}

func New(root string, adapters map[string]lang.Adapter, aocClient *aoc.Client, out, errOut io.Writer) *Runner {
	return &Runner{
		Root:     root,
		Paths:    paths.New(root),
		Adapters: adapters,
		AOC:      aocClient,
		Out:      out,
		Err:      errOut,
	}
}

func (r *Runner) Scaffold(ctx context.Context, target day.Target, langs []string) error {
	fmt.Fprintf(r.Out, "%s\n", target)
	r.ensureInput(ctx, target)
	r.ensureExample(target)

	var errs []error
	for _, name := range langs {
		adapter, ok := r.Adapters[name]
		if !ok {
			errs = append(errs, fmt.Errorf("unknown language %q", name))
			continue
		}
		result, err := adapter.Scaffold(ctx, r.Root, target.Year, target.Day)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s failed to scaffold", name))
			fmt.Fprintf(r.Err, "warning: %s: %s\n", name, stripANSI(err.Error()))
			continue
		}
		for _, path := range result.Created {
			fmt.Fprintf(r.Out, "  %-6s wrote    %s\n", name, r.rel(path))
		}
		for _, path := range result.Skipped {
			if r.isDayFile(name, target, path) {
				fmt.Fprintf(r.Out, "  %-6s kept     %s\n", name, r.rel(path))
			}
		}
	}
	return errors.Join(errs...)
}

func (r *Runner) ensureInput(ctx context.Context, target day.Target) {
	path := r.Paths.InputFile(target.Year, target.Day)
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		fmt.Fprintf(r.Err, "warning: read %s: %v\n", r.rel(path), err)
		return
	}
	if err == nil && len(data) > 0 {
		fmt.Fprintf(r.Out, "  %-6s using    %s\n", "input", r.rel(path))
		return
	}
	if os.IsNotExist(err) {
		if err := fsutil.WriteAtomic(path, nil, 0o644); err != nil {
			fmt.Fprintf(r.Err, "warning: create %s: %v\n", r.rel(path), err)
			return
		}
		fmt.Fprintf(r.Out, "  %-6s created  %s\n", "input", r.rel(path))
	} else {
		fmt.Fprintf(r.Out, "  %-6s empty    %s\n", "input", r.rel(path))
	}

	if r.AOC == nil || r.AOC.Session == "" {
		fmt.Fprintf(r.Out, "  %-6s skipped  input download (AOC_SESSION is not set)\n", "input")
		return
	}
	body, err := r.AOC.FetchInput(ctx, target.Year, target.Day)
	if err != nil {
		fmt.Fprintf(r.Err, "warning: could not download input: %v\n", err)
		return
	}
	if err := fsutil.WriteAtomic(path, body, 0o644); err != nil {
		fmt.Fprintf(r.Err, "warning: write %s: %v\n", r.rel(path), err)
		return
	}
	fmt.Fprintf(r.Out, "  %-6s fetched  %s\n", "input", r.rel(path))
}

func (r *Runner) ensureExample(target day.Target) {
	path := r.Paths.ExampleFile(target.Year, target.Day)
	if _, err := os.Stat(path); err == nil {
		fmt.Fprintf(r.Out, "  %-6s using    %s\n", "example", r.rel(path))
		return
	} else if !os.IsNotExist(err) {
		fmt.Fprintf(r.Err, "warning: stat %s: %v\n", r.rel(path), err)
		return
	}
	if err := fsutil.WriteAtomic(path, nil, 0o644); err != nil {
		fmt.Fprintf(r.Err, "warning: create %s: %v\n", r.rel(path), err)
		return
	}
	fmt.Fprintf(r.Out, "  %-6s created  %s\n", "example", r.rel(path))
}

func (r *Runner) Run(ctx context.Context, target day.Target, langs []string, example bool) (Report, error) {
	report := Report{Results: make(map[string]map[int]string)}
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
	if len(data) == 0 {
		if example {
			return report, fmt.Errorf("example input is empty: %s", r.rel(inputPath))
		}
		return report, fmt.Errorf("input is empty: %s\nSet AOC_SESSION and run `advent new --year %d --day %d`, or paste your puzzle input", r.rel(inputPath), target.Year, target.Day)
	}

	fmt.Fprintf(r.Out, "%s\n", target)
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
		parts, runErr := r.runLanguage(ctx, adapter, target, data)
		if len(parts) > 0 {
			report.Results[name] = parts
		}
		if runErr != nil {
			errs = append(errs, fmt.Errorf("%s: %w", name, runErr))
		}
	}
	return report, errors.Join(errs...)
}

func (r *Runner) runLanguage(ctx context.Context, adapter lang.Adapter, target day.Target, input []byte) (parts map[int]string, err error) {
	prepared, err := adapter.Prepare(ctx, r.Root, target.Year, target.Day)
	if err != nil {
		fmt.Fprintf(r.Out, "%-6s error\n", adapter.Name())
		r.printIndented(err.Error())
		return nil, errors.New("failed to prepare")
	}
	defer func() {
		if closeErr := prepared.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}()

	fmt.Fprintf(r.Out, "%-6s\n", adapter.Name())
	parts = make(map[int]string, 2)
	var failures int
	for part := 1; part <= 2; part++ {
		result, runErr := prepared.RunPart(ctx, part, input)
		if runErr != nil {
			fmt.Fprintf(r.Out, "  part %d: error\n", part)
			r.printIndented(runErr.Error())
			failures++
			continue
		}
		answer := strings.TrimSpace(result.Stdout)
		if answer == "" {
			fmt.Fprintf(r.Out, "  part %d: (no output)\n", part)
			failures++
			continue
		}
		parts[part] = answer
		fmt.Fprintf(r.Out, "  part %d: %s (%s)\n", part, answer, formatDuration(result.Duration))
	}
	if failures > 0 {
		return parts, fmt.Errorf("%d part(s) failed", failures)
	}
	return parts, nil
}

var ansiPattern = regexp.MustCompile(`\x1b\[[0-9;]*[A-Za-z]`)

func stripANSI(message string) string {
	return ansiPattern.ReplaceAllString(message, "")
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
		return path == p.GoSolutionFile(target.Year, target.Day) || path == p.GoMainFile(target.Year, target.Day)
	case "gleam":
		return path == p.GleamDayFile(target.Year, target.Day) || path == p.GleamRunnerFile(target.Year, target.Day)
	case "js":
		return path == p.JSDayFile(target.Year, target.Day)
	default:
		return false
	}
}

func formatDuration(d time.Duration) string {
	if d < time.Microsecond {
		return d.String()
	}
	return d.Round(time.Microsecond).String()
}
