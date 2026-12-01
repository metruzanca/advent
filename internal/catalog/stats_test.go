package catalog

import "testing"

func TestStats(t *testing.T) {
	c := load(t)
	stats := c.Stats()
	if len(stats) != len(c.Years) {
		t.Fatalf("stats = %d years, want %d", len(stats), len(c.Years))
	}
	var puzzles, tags, desc int
	for _, year := range stats {
		if year.Puzzles == 0 {
			t.Fatalf("%d has no puzzles", year.Year)
		}
		if year.Lead2 <= year.Lead1 {
			t.Errorf("%d part two total (%v) should exceed part one (%v)", year.Year, year.Lead2, year.Lead1)
		}
		if year.Jump() != year.Lead2-year.Lead1 {
			t.Errorf("%d Jump mismatch", year.Year)
		}
		puzzles += year.Puzzles
		tags += year.Tags
		desc += year.DescChars
	}
	if puzzles != len(c.Puzzles) {
		t.Errorf("counted %d puzzles, want %d", puzzles, len(c.Puzzles))
	}
	explicit := 0
	for _, puzzle := range c.Puzzles {
		explicit += len(puzzle.Codes)
	}
	if tags != explicit {
		t.Errorf("tag total = %d, want %d", tags, explicit)
	}
	if desc == 0 {
		t.Error("description characters total is zero")
	}
	// 2025 is a twelve-day season, so its puzzle count must be lower.
	for _, year := range stats {
		if year.Year == 2025 && year.Puzzles != 12 {
			t.Errorf("2025 has %d puzzles, want 12", year.Puzzles)
		}
		if year.Year == 2024 && year.Puzzles != 25 {
			t.Errorf("2024 has %d puzzles, want 25", year.Puzzles)
		}
	}
}
