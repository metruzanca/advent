package lang

import (
	"bytes"
	"errors"
	"io"
	"os/exec"
	"strings"
	"time"
)

// RunOptions carries where a solution's own output should be forwarded while it
// runs. A nil writer discards that stream, but both streams are always captured
// for the answer, the timing marker, and error reporting.
type RunOptions struct {
	Stdout io.Writer
	Stderr io.Writer
	// Runs is how many timed iterations the runtime should perform in a single
	// process. Zero and one both mean a single run. Runtimes must loop in one
	// process so engines with a JIT can warm up.
	Runs int
}

// Exec runs a prepared command with input on stdin, forwarding stdout and
// stderr to out as they are produced and capturing both. The command's Dir and
// Env must already be set by the adapter.
//
// Every language runs its solution through this function so log forwarding,
// timing markers, and error reporting behave the same everywhere.
func Exec(cmd *exec.Cmd, input []byte, out RunOptions) (RunResult, error) {
	cmd.Stdin = bytes.NewReader(input)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = tee(&stdout, out.Stdout)
	cmd.Stderr = tee(&stderr, out.Stderr)
	start := time.Now()
	err := cmd.Run()
	timing, cleanStderr := ParseTiming(stderr.String())
	result := RunResult{
		Stdout:   stdout.String(),
		Stderr:   cleanStderr,
		Duration: time.Since(start),
		Timing:   timing,
	}
	if err != nil {
		msg := strings.TrimSpace(cleanStderr)
		if msg == "" {
			msg = strings.TrimSpace(result.Stdout)
		}
		if msg == "" {
			msg = err.Error()
		}
		return result, errors.New(msg)
	}
	return result, nil
}

func tee(capture *bytes.Buffer, forward io.Writer) io.Writer {
	if forward == nil {
		return capture
	}
	return io.MultiWriter(capture, forward)
}
