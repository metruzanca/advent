package lang

import (
	"strconv"
	"strings"
	"time"
)

const timingMarker = "ADVENT_TIMING "

type Timing struct {
	Parse    time.Duration
	Solve    time.Duration
	HasParse bool
}

// ParseTiming removes an ADVENT_TIMING marker from stderr and returns the
// parsed timing plus the remaining stderr.
func ParseTiming(stderr string) (*Timing, string) {
	lines := strings.Split(stderr, "\n")
	cleaned := make([]string, 0, len(lines))
	var timing *Timing
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, timingMarker) {
			if timing == nil {
				timing = parseTimingLine(trimmed)
			}
			continue
		}
		cleaned = append(cleaned, line)
	}
	return timing, strings.Join(cleaned, "\n")
}

// IsTimingMarker reports whether a stderr line is the hidden timing marker.
func IsTimingMarker(line string) bool {
	return strings.HasPrefix(strings.TrimSpace(line), timingMarker)
}

func parseTimingLine(line string) *Timing {
	fields := strings.Fields(strings.TrimPrefix(line, timingMarker))
	timing := &Timing{}
	seen := false
	for _, field := range fields {
		switch {
		case strings.HasPrefix(field, "parse_ns="):
			ns, err := strconv.ParseInt(strings.TrimPrefix(field, "parse_ns="), 10, 64)
			if err != nil {
				return nil
			}
			if ns >= 0 {
				timing.Parse = time.Duration(ns)
				timing.HasParse = true
			}
			seen = true
		case strings.HasPrefix(field, "solve_ns="):
			ns, err := strconv.ParseInt(strings.TrimPrefix(field, "solve_ns="), 10, 64)
			if err != nil {
				return nil
			}
			timing.Solve = time.Duration(ns)
			seen = true
		}
	}
	if !seen {
		return nil
	}
	return timing
}
