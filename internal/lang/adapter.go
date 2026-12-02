package lang

import (
	"context"
	"strings"
	"time"
)

// Tool describes the executables a language can run with. The command chosen
// during `advent init` is stored in advent.toml as [<language>] cmd = "<name>".
type Tool struct {
	// Default is used when the project has no configured command.
	Default string
	// Candidates are executable names looked up on PATH, in preference order.
	Candidates []string
	// VersionArgs print the executable's version.
	VersionArgs []string
	// MinimumVersion hides detected executables older than this, for example
	// "3.9" for Python. An empty value keeps every candidate.
	MinimumVersion string
}

// CommandOrDefault returns command when it is set, otherwise fallback.
func CommandOrDefault(command, fallback string) string {
	if command = strings.TrimSpace(command); command != "" {
		return command
	}
	return fallback
}

// RunsOrDefault returns runs when it is positive, otherwise 1.
func RunsOrDefault(runs int) int {
	if runs < 1 {
		return 1
	}
	return runs
}

type ScaffoldResult struct {
	Created []string
	Skipped []string
}

func (r *ScaffoldResult) Add(path string, created bool) {
	if created {
		r.Created = append(r.Created, path)
	} else {
		r.Skipped = append(r.Skipped, path)
	}
}

func (r *ScaffoldResult) Merge(other ScaffoldResult) {
	r.Created = append(r.Created, other.Created...)
	r.Skipped = append(r.Skipped, other.Skipped...)
}

type RunResult struct {
	Stdout string
	Stderr string
	// Duration is the whole process wall time, including startup and any
	// repeated runs. Use Timing for per-function measurements.
	Duration time.Duration
	Timing   *Timing
}

type Prepared interface {
	// RunPart runs one part of the day, forwarding the solution's own output to
	// out as it is produced. out.Runs tells the runtime how many timed
	// iterations to perform in its single process.
	RunPart(ctx context.Context, part int, input []byte, out RunOptions) (RunResult, error)
	Close() error
}

type Adapter interface {
	Name() string

	// Tool describes the executables this language can run with.
	Tool() Tool

	// Init creates the language project and generated runtime files.
	Init(ctx context.Context, root, command string) (ScaffoldResult, error)

	// Scaffold creates the files for a specific day without touching existing
	// user solution files.
	Scaffold(ctx context.Context, root string, year, day int, command string) (ScaffoldResult, error)

	// Prepare builds whatever is needed to run a day. The returned Prepared
	// value is closed by the caller.
	Prepare(ctx context.Context, root string, year, day int, command string) (Prepared, error)

	// WatchTargets returns files or directories whose changes should trigger a
	// rerun of this language.
	WatchTargets(root string, year, day int) []string
}

type MissingToolchainError struct {
	Tool string
	Hint string
}

func (e *MissingToolchainError) Error() string {
	if e.Hint != "" {
		return e.Tool + " was not found in PATH; " + e.Hint
	}
	return e.Tool + " was not found in PATH"
}
