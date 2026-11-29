package lang

import (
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
