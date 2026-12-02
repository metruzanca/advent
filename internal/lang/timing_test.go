package lang

import (
	"strings"
	"testing"
	"time"
)

func TestParseTimingWithMarker(t *testing.T) {
	timing, cleaned := ParseTiming("warning: something\nADVENT_TIMING parse_ns=5000 solve_ns=10000\ntrace\n")
	if timing == nil {
		t.Fatal("expected timing")
	}
	if !timing.HasParse || timing.Parse != 5*time.Microsecond || timing.Solve != 10*time.Microsecond {
		t.Fatalf("unexpected timing: %+v", timing)
	}
	if timing.Runs != 1 {
		t.Fatalf("unexpected run count: %d", timing.Runs)
	}
	if cleaned != "warning: something\ntrace\n" {
		t.Fatalf("unexpected cleaned stderr: %q", cleaned)
	}
}

func TestParseTimingWithoutParse(t *testing.T) {
	timing, _ := ParseTiming("ADVENT_TIMING parse_ns=-1 solve_ns=10000\n")
	if timing == nil {
		t.Fatal("expected timing")
	}
	if timing.HasParse {
		t.Fatal("did not expect parse timing")
	}
	if timing.Solve != 10*time.Microsecond {
		t.Fatalf("unexpected solve timing: %v", timing.Solve)
	}
}

func TestParseTimingWithoutMarker(t *testing.T) {
	timing, cleaned := ParseTiming("plain stderr\n")
	if timing != nil {
		t.Fatalf("unexpected timing: %+v", timing)
	}
	if cleaned != "plain stderr\n" {
		t.Fatalf("unexpected cleaned stderr: %q", cleaned)
	}
}

func TestParseTimingMalformed(t *testing.T) {
	timing, cleaned := ParseTiming("ADVENT_TIMING parse_ns=nope solve_ns=1\n")
	if timing != nil {
		t.Fatalf("unexpected timing: %+v", timing)
	}
	if cleaned != "" {
		t.Fatalf("marker should still be removed, got %q", cleaned)
	}
}

func TestParseTimingNegativeSolve(t *testing.T) {
	timing, _ := ParseTiming("ADVENT_TIMING parse_ns=-1 solve_ns=-1\n")
	if timing != nil {
		t.Fatalf("unexpected timing: %+v", timing)
	}
}

func TestParseTimingAveragesRuns(t *testing.T) {
	stderr := strings.Join([]string{
		"ADVENT_TIMING parse_ns=5000 solve_ns=100000",
		"ADVENT_TIMING parse_ns=1000 solve_ns=10000",
		"ADVENT_TIMING parse_ns=2000 solve_ns=30000",
		"ADVENT_TIMING parse_ns=3000 solve_ns=20000",
		"ADVENT_TIMING parse_ns=3000 solve_ns=40000",
	}, "\n")
	timing, cleaned := ParseTiming(stderr)
	if timing == nil {
		t.Fatal("expected timing")
	}
	if timing.Runs != 5 {
		t.Fatalf("unexpected run count: %d", timing.Runs)
	}
	if !timing.HasParse {
		t.Fatal("expected parse timing")
	}
	if want := 2250 * time.Nanosecond; timing.Parse != want {
		t.Fatalf("parse = %v, want %v", timing.Parse, want)
	}
	if want := 25 * time.Microsecond; timing.Solve != want {
		t.Fatalf("solve = %v, want %v", timing.Solve, want)
	}
	if cleaned != "" {
		t.Fatalf("markers should be removed, got %q", cleaned)
	}
}

func TestParseTimingDropsSlowestNotFirst(t *testing.T) {
	timing, _ := ParseTiming(strings.Join([]string{
		"ADVENT_TIMING parse_ns=-1 solve_ns=10000",
		"ADVENT_TIMING parse_ns=-1 solve_ns=100000",
		"ADVENT_TIMING parse_ns=-1 solve_ns=20000",
	}, "\n"))
	if timing == nil {
		t.Fatal("expected timing")
	}
	if want := 15 * time.Microsecond; timing.Solve != want {
		t.Fatalf("solve = %v, want %v", timing.Solve, want)
	}
}

func TestParseTimingDropsOneSlowestTie(t *testing.T) {
	timing, _ := ParseTiming(strings.Join([]string{
		"ADVENT_TIMING parse_ns=-1 solve_ns=10000",
		"ADVENT_TIMING parse_ns=-1 solve_ns=20000",
		"ADVENT_TIMING parse_ns=-1 solve_ns=20000",
	}, "\n"))
	if timing == nil {
		t.Fatal("expected timing")
	}
	if want := 15 * time.Microsecond; timing.Solve != want {
		t.Fatalf("solve = %v, want %v", timing.Solve, want)
	}
}

func TestParseTimingWithoutParseAcrossRuns(t *testing.T) {
	timing, _ := ParseTiming(strings.Join([]string{
		"ADVENT_TIMING parse_ns=-1 solve_ns=10000",
		"ADVENT_TIMING parse_ns=-1 solve_ns=20000",
		"ADVENT_TIMING parse_ns=-1 solve_ns=30000",
	}, "\n"))
	if timing == nil {
		t.Fatal("expected timing")
	}
	if timing.HasParse {
		t.Fatal("did not expect parse timing")
	}
	if timing.Runs != 3 {
		t.Fatalf("unexpected run count: %d", timing.Runs)
	}
	if want := 15 * time.Microsecond; timing.Solve != want {
		t.Fatalf("solve = %v, want %v", timing.Solve, want)
	}
}

func TestParseTimingSkipsMalformedLine(t *testing.T) {
	timing, cleaned := ParseTiming(strings.Join([]string{
		"ADVENT_TIMING parse_ns=nope solve_ns=10000",
		"ADVENT_TIMING parse_ns=-1 solve_ns=10000",
		"ADVENT_TIMING parse_ns=-1 solve_ns=20000",
		"ADVENT_TIMING parse_ns=-1 solve_ns=30000",
	}, "\n"))
	if timing == nil {
		t.Fatal("expected timing")
	}
	if timing.Runs != 3 {
		t.Fatalf("unexpected run count: %d", timing.Runs)
	}
	if want := 15 * time.Microsecond; timing.Solve != want {
		t.Fatalf("solve = %v, want %v", timing.Solve, want)
	}
	if cleaned != "" {
		t.Fatalf("markers should be removed, got %q", cleaned)
	}
}

func TestMeanWithoutSlowest(t *testing.T) {
	cases := map[string]struct {
		samples []time.Duration
		want    time.Duration
	}{
		"empty":        {nil, 0},
		"single":       {[]time.Duration{7 * time.Nanosecond}, 7 * time.Nanosecond},
		"two":          {[]time.Duration{10, 30}, 10},
		"tie":          {[]time.Duration{10, 20, 20}, 15},
		"unsorted max": {[]time.Duration{10, 50, 20, 30}, 20},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := meanWithoutSlowest(tc.samples); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
