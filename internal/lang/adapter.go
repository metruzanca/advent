package lang

import (
	"context"
	"time"
)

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
	Stdout   string
	Stderr   string
	Duration time.Duration
	Timing   *Timing
}

type Prepared interface {
	RunPart(ctx context.Context, part int, input []byte) (RunResult, error)
	Close() error
}

type Adapter interface {
	Name() string

	// Init creates the language project and generated runtime files.
	Init(ctx context.Context, root string) (ScaffoldResult, error)

	// Scaffold creates the files for a specific day without touching existing
	// user solution files.
	Scaffold(ctx context.Context, root string, year, day int) (ScaffoldResult, error)

	// Prepare builds whatever is needed to run a day. The returned Prepared
	// value is closed by the caller.
	Prepare(ctx context.Context, root string, year, day int) (Prepared, error)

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
