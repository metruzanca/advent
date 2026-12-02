package lang

import (
	"bytes"
	"os/exec"
	"strings"
	"testing"
)

func TestExecCapturesAndForwardsBothStreams(t *testing.T) {
	cmd := exec.Command("sh", "-c", strings.Join([]string{
		`printf 'log one\n'`,
		`printf 'warn one\n' >&2`,
		`printf 'ADVENT_TIMING parse_ns=5 solve_ns=7\n' >&2`,
		`printf '42\n'`,
	}, "; "))
	var out, errOut bytes.Buffer
	result, err := Exec(cmd, []byte("input"), RunOptions{Stdout: &out, Stderr: &errOut})
	if err != nil {
		t.Fatalf("Exec: %v", err)
	}
	if got, want := result.Stdout, "log one\n42\n"; got != want {
		t.Fatalf("captured stdout = %q, want %q", got, want)
	}
	// Exec forwards the raw stream, marker included. The runner filters the
	// marker on its way to the screen.
	if got, want := out.String(), "log one\n42\n"; got != want {
		t.Fatalf("forwarded stdout = %q, want %q", got, want)
	}
	if !strings.Contains(errOut.String(), "warn one") || !strings.Contains(errOut.String(), "ADVENT_TIMING") {
		t.Fatalf("forwarded stderr = %q", errOut.String())
	}
	if strings.Contains(result.Stderr, "ADVENT_TIMING") {
		t.Fatalf("captured stderr still holds the marker: %q", result.Stderr)
	}
	if result.Timing == nil || result.Timing.Solve != 7 || result.Timing.Parse != 5 || !result.Timing.HasParse {
		t.Fatalf("timing = %+v", result.Timing)
	}
}

func TestExecReturnsStderrAsTheError(t *testing.T) {
	cmd := exec.Command("sh", "-c", `printf 'log before\n'; printf 'exploded\n' >&2; exit 3`)
	var out, errOut bytes.Buffer
	result, err := Exec(cmd, nil, RunOptions{Stdout: &out, Stderr: &errOut})
	if err == nil {
		t.Fatal("expected an error")
	}
	if err.Error() != "exploded" {
		t.Fatalf("error = %q, want the stderr text", err)
	}
	if !strings.Contains(out.String(), "log before") {
		t.Fatalf("stdout was not forwarded before the failure: %q", out.String())
	}
	if result.Duration <= 0 {
		t.Fatalf("duration = %v", result.Duration)
	}
}

func TestExecFallsBackToExitError(t *testing.T) {
	cmd := exec.Command("sh", "-c", "exit 3")
	result, err := Exec(cmd, nil, RunOptions{})
	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), "exit status 3") {
		t.Fatalf("error = %q", err)
	}
	if result.Stdout != "" || result.Stderr != "" {
		t.Fatalf("result = %+v", result)
	}
}
