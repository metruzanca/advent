package runner

import (
	"bytes"
	"strings"
	"testing"
)

func TestAnswerStreamForwardsEverythingButTheAnswer(t *testing.T) {
	cases := []struct {
		name   string
		chunks []string
		want   string
	}{
		{"logs then answer", []string{"one\n", "two\n", "42\n"}, "one\ntwo\n"},
		{"answer only", []string{"42\n"}, ""},
		{"no trailing newline", []string{"one\n42"}, "one\n"},
		{"no newline at all", []string{"42"}, ""},
		{"blank lines are skipped", []string{"one\n\n\ntwo\n\n42\n"}, "one\ntwo\n"},
		{"crlf", []string{"one\r\n42\r\n"}, "one\n"},
		{"split mid line", []string{"hel", "lo\nwor", "ld\n7\n"}, "hello\nworld\n"},
		{"single log line", []string{"only\n"}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			stream := newAnswerStream(nil, &out)
			for _, chunk := range tc.chunks {
				if _, err := stream.Write([]byte(chunk)); err != nil {
					t.Fatal(err)
				}
			}
			if err := stream.Close(); err != nil {
				t.Fatal(err)
			}
			if got := out.String(); got != prefixLines(tc.want) {
				t.Fatalf("forwarded %q, want %q", got, prefixLines(tc.want))
			}
		})
	}
}

func TestAnswerStreamForwardsLogsWhileRunning(t *testing.T) {
	var out bytes.Buffer
	stream := newAnswerStream(nil, &out)
	// The newest line is always held back because it may turn out to be the
	// answer, so output trails the program by one line.
	if _, err := stream.Write([]byte("first log\n")); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != "" {
		t.Fatalf("forwarded %q, want nothing yet", got)
	}
	if _, err := stream.Write([]byte("second log\n")); err != nil {
		t.Fatal(err)
	}
	if got, want := out.String(), "  │ first log\n"; got != want {
		t.Fatalf("forwarded %q while running, want %q", got, want)
	}
	if _, err := stream.Write([]byte("42\n")); err != nil {
		t.Fatal(err)
	}
	if err := stream.Close(); err != nil {
		t.Fatal(err)
	}
	if got, want := out.String(), "  │ first log\n  │ second log\n"; got != want {
		t.Fatalf("forwarded %q, want %q", got, want)
	}
}

func TestStderrStreamFiltersTimingMarker(t *testing.T) {
	var out bytes.Buffer
	stream := newStderrStream(nil, &out)
	_, _ = stream.Write([]byte("warning: one\nADVENT_TIMING parse_ns=1 solve_ns=2\n"))
	_, _ = stream.Write([]byte("warning: two"))
	if err := stream.Close(); err != nil {
		t.Fatal(err)
	}
	want := "  │ warning: one\n  │ warning: two\n"
	if got := out.String(); got != want {
		t.Fatalf("forwarded %q, want %q", got, want)
	}
	if !stream.Wrote() {
		t.Fatal("Wrote should be true")
	}
}

func TestStderrStreamOnlyMarkerDoesNotCountAsOutput(t *testing.T) {
	var out bytes.Buffer
	stream := newStderrStream(nil, &out)
	_, _ = stream.Write([]byte("ADVENT_TIMING parse_ns=1 solve_ns=2\n"))
	if err := stream.Close(); err != nil {
		t.Fatal(err)
	}
	if out.Len() != 0 {
		t.Fatalf("forwarded %q, want nothing", out.String())
	}
	if stream.Wrote() {
		t.Fatal("Wrote should be false when only the marker was written")
	}
}

func TestStderrStreamSkipsBlankLines(t *testing.T) {
	var out bytes.Buffer
	stream := newStderrStream(nil, &out)
	_, _ = stream.Write([]byte("\n  \nreal\n"))
	if err := stream.Close(); err != nil {
		t.Fatal(err)
	}
	if got, want := out.String(), "  │ real\n"; got != want {
		t.Fatalf("forwarded %q, want %q", got, want)
	}
}

func TestStderrStreamSuppressesTodoDiagnostics(t *testing.T) {
	cases := []struct {
		name string
		text string
	}{
		{"go", "part 1 not implemented\n"},
		{"javascript", "Error: part 1 not implemented\n    at part1 (/tmp/day.js:2:9)\n"},
		{"csharp", "System.NotImplementedException: part 1\n   at Aoc2024.Day01.Part1(String input)\n"},
		{"gleam", "\x1b[31;1mruntime error\x1b[39m: todo\x1b[0m\n\n`todo` expression evaluated. This code has not yet been implemented.\nstacktrace:\n  day.main src/day.gleam:2\n"},
		{"python", "Traceback (most recent call last):\n  File \"day.py\", line 2, in <module>\n    part1(input)\nNotImplementedError: part 1\n"},
		{"scala", "scala.NotImplementedError: part 1\n\tat aoc2024.Day01$.part1(Day01.scala:4)\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			stream := newStderrStream(nil, &out)
			_, _ = stream.Write([]byte(tc.text))
			if err := stream.Close(); err != nil {
				t.Fatal(err)
			}
			if out.Len() != 0 {
				t.Fatalf("forwarded todo diagnostic %q", out.String())
			}
			if !stream.Todo() {
				t.Fatal("Todo should be true")
			}
			if stream.Wrote() {
				t.Fatal("Wrote should be false when only the todo diagnostic was written")
			}
		})
	}
}

func TestStderrStreamKeepsLogsBeforeTodo(t *testing.T) {
	var out bytes.Buffer
	stream := newStderrStream(nil, &out)
	_, _ = stream.Write([]byte("warning: loading\npart 2 not implemented\n"))
	if err := stream.Close(); err != nil {
		t.Fatal(err)
	}
	if want := "  │ warning: loading\n"; out.String() != want {
		t.Fatalf("forwarded %q, want %q", out.String(), want)
	}
	if !stream.Todo() {
		t.Fatal("Todo should be true")
	}
	if !stream.Wrote() {
		t.Fatal("Wrote should be true because the warning was shown")
	}
}

func TestStderrStreamFlushesRealTraceback(t *testing.T) {
	var out bytes.Buffer
	stream := newStderrStream(nil, &out)
	text := "Traceback (most recent call last):\n  File \"day.py\", line 2, in <module>\n    part1(input)\nValueError: boom\n"
	_, _ = stream.Write([]byte(text))
	if err := stream.Close(); err != nil {
		t.Fatal(err)
	}
	if got, want := out.String(), prefixLines(strings.TrimSuffix(text, "\n")); got != want {
		t.Fatalf("forwarded %q, want %q", got, want)
	}
	if stream.Todo() {
		t.Fatal("Todo should be false for a real error")
	}
	if !stream.Wrote() {
		t.Fatal("Wrote should be true")
	}
}

// prefixLines applies the default log gutter to non-empty lines so tests can
// state their expectations in plain text.
func prefixLines(text string) string {
	text = strings.TrimSuffix(text, "\n")
	if text == "" {
		return ""
	}
	var b strings.Builder
	for _, line := range strings.Split(text, "\n") {
		b.WriteString("  │ ")
		b.WriteString(line)
		b.WriteString("\n")
	}
	return b.String()
}
