package catalog

import "time"

// YearStats aggregates one event year.
type YearStats struct {
	Year int
	// Puzzles is the number of published problems; 2025 had a twelve-day
	// season, so year totals are not directly comparable across years.
	Puzzles int
	// Lead1 and Lead2 sum the first-ten-solver times of each part.
	Lead1 time.Duration
	Lead2 time.Duration
	// Trail2 sums the 2500th-star times of part two.
	Trail2 time.Duration
	// DescChars sums the character counts of both parts of every statement.
	DescChars int
	// LOC sums the author's reference solution lines, when published.
	LOC int
	// Comments sums megathread replies.
	Comments int
	// Tags sums category memberships, so one puzzle with four tags counts
	// four times.
	Tags int
}

// Jump is how much harder part two was than part one across the year.
func (s YearStats) Jump() time.Duration {
	return s.Lead2 - s.Lead1
}

// Stats aggregates every year in the catalog, oldest first.
func (c *Catalog) Stats() []YearStats {
	index := make(map[int]*YearStats, len(c.Years))
	out := make([]YearStats, 0, len(c.Years))
	for _, year := range c.Years {
		index[year] = nil
	}
	for _, puzzle := range c.Puzzles {
		stats, ok := index[puzzle.Year]
		if !ok || stats == nil {
			stats = &YearStats{Year: puzzle.Year}
			index[puzzle.Year] = stats
		}
		stats.Puzzles++
		stats.Lead1 += puzzle.Lead1
		stats.Lead2 += puzzle.Lead2
		stats.Trail2 += puzzle.Trail2
		stats.DescChars += puzzle.DescPart1 + puzzle.DescPart2
		stats.LOC += totalLOC(puzzle)
		stats.Comments += puzzle.Comments
		stats.Tags += len(puzzle.Codes)
	}
	for _, year := range c.Years {
		if stats := index[year]; stats != nil {
			out = append(out, *stats)
		}
	}
	return out
}
