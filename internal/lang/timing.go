package lang

import (
	"strconv"
	"strings"
	"time"
)

const (
	timingMarker = "ADVENT_TIMING "

	// DefaultTimingRuns is how many times a runtime runs parse and the part in
	// one process when timings are requested.
	DefaultTimingRuns = 5
)

type Timing struct {
	Parse    time.Duration
	Solve    time.Duration
	HasParse bool
	// Runs is the number of timing samples received from the runtime.
	Runs int
}

type timingSample struct {
	parse    time.Duration
	solve    time.Duration
	hasParse bool
	hasSolve bool
}

type timingSamples struct {
	parse []time.Duration
	solve []time.Duration
}

// ParseTiming removes ADVENT_TIMING markers from stderr and returns the
// averaged timing plus the remaining stderr. Runtimes emit one marker per run;
// the slowest sample of each metric is dropped before averaging.
func ParseTiming(stderr string) (*Timing, string) {
	lines := strings.Split(stderr, "\n")
	cleaned := make([]string, 0, len(lines))
	var samples timingSamples
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, timingMarker) {
			if sample, ok := parseTimingLine(trimmed); ok {
				samples.add(sample)
			}
			continue
		}
		cleaned = append(cleaned, line)
	}
	return samples.timing(), strings.Join(cleaned, "\n")
}

// IsTimingMarker reports whether a stderr line is the hidden timing marker.
func IsTimingMarker(line string) bool {
	return strings.HasPrefix(strings.TrimSpace(line), timingMarker)
}

func parseTimingLine(line string) (timingSample, bool) {
	fields := strings.Fields(strings.TrimPrefix(line, timingMarker))
	var sample timingSample
	for _, field := range fields {
		switch {
		case strings.HasPrefix(field, "parse_ns="):
			ns, err := strconv.ParseInt(strings.TrimPrefix(field, "parse_ns="), 10, 64)
			if err != nil {
				return timingSample{}, false
			}
			if ns >= 0 {
				sample.parse = time.Duration(ns)
				sample.hasParse = true
			}
		case strings.HasPrefix(field, "solve_ns="):
			ns, err := strconv.ParseInt(strings.TrimPrefix(field, "solve_ns="), 10, 64)
			if err != nil {
				return timingSample{}, false
			}
			if ns >= 0 {
				sample.solve = time.Duration(ns)
				sample.hasSolve = true
			}
		}
	}
	if !sample.hasParse && !sample.hasSolve {
		return timingSample{}, false
	}
	return sample, true
}

func (s *timingSamples) add(sample timingSample) {
	if sample.hasParse {
		s.parse = append(s.parse, sample.parse)
	}
	if sample.hasSolve {
		s.solve = append(s.solve, sample.solve)
	}
}

func (s timingSamples) timing() *Timing {
	if len(s.parse) == 0 && len(s.solve) == 0 {
		return nil
	}
	timing := &Timing{Runs: len(s.solve)}
	if timing.Runs == 0 {
		timing.Runs = len(s.parse)
	}
	if len(s.parse) > 0 {
		timing.Parse = meanWithoutSlowest(s.parse)
		timing.HasParse = true
	}
	if len(s.solve) > 0 {
		timing.Solve = meanWithoutSlowest(s.solve)
	}
	return timing
}

// meanWithoutSlowest drops one occurrence of the largest sample and averages
// the rest. A single sample is returned unchanged.
func meanWithoutSlowest(samples []time.Duration) time.Duration {
	if len(samples) == 0 {
		return 0
	}
	if len(samples) == 1 {
		return samples[0]
	}
	var sum time.Duration
	slowest := samples[0]
	for _, sample := range samples {
		sum += sample
		if sample > slowest {
			slowest = sample
		}
	}
	return (sum - slowest) / time.Duration(len(samples)-1)
}
