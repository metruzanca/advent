package catalog

import (
	"math/rand/v2"
	"sort"
	"strings"
	"time"
)

// SortKey names a puzzle ordering.
type SortKey string

const (
	// SortByYear is the default: chronological, then by day.
	SortByYear     SortKey = "year"
	SortByLead     SortKey = "lead"
	SortByTrail    SortKey = "trail"
	SortByRank     SortKey = "rank"
	SortByComments SortKey = "comments"
	SortByDesc     SortKey = "desc"
	SortByLOC      SortKey = "loc"
)

// SortKeys lists the keys accepted on the command line, in help order.
var SortKeys = []string{
	string(SortByYear), string(SortByRank), string(SortByLead),
	string(SortByTrail), string(SortByComments), string(SortByDesc), string(SortByLOC),
}

// ParseSortKey validates a --sort value.
func ParseSortKey(s string) (SortKey, bool) {
	key := SortKey(strings.ToLower(strings.TrimSpace(s)))
	for _, known := range SortKeys {
		if string(key) == known {
			return key, true
		}
	}
	return "", false
}

// Status filters on whether the puzzle is already solved locally.
type Status int

const (
	StatusAny Status = iota
	StatusSolved
	StatusUnsolved
)

// Filter narrows a selection. Zero values match everything.
type Filter struct {
	// Years limits by event year.
	Years []int
	// Days limits by day of December.
	Days []int
	// Categories requires every listed category to be present.
	Categories []*Category
	// Difficulties limits by bucket name. Empty matches all buckets.
	Difficulties []string
	// MinLead and MaxLead bound the first-ten-solvers part two time.
	MinLead time.Duration
	MaxLead time.Duration
	// MinTrail and MaxTrail bound the 2500th-star part two time.
	MinTrail time.Duration
	MaxTrail time.Duration
	// Text matches a case-insensitive substring of the title.
	Text string
	// Status filters on the local solved set.
	Status Status
	// Solved is the local solved set, keyed by Puzzle.Key.
	Solved map[string]bool
}

// Query combines a filter with ordering and paging.
type Query struct {
	Filter
	Sort    SortKey
	Reverse bool
	// Limit caps the result count. Zero means no limit.
	Limit int
	// Random shuffles the filtered result before applying Limit.
	Random bool
	// Rand overrides the random source, which makes Random reproducible in
	// tests.
	Rand *rand.Rand
}

func (f Filter) match(c *Catalog, p *Puzzle) bool {
	if len(f.Years) > 0 && !containsInt(f.Years, p.Year) {
		return false
	}
	if len(f.Days) > 0 && !containsInt(f.Days, p.Day) {
		return false
	}
	for _, category := range f.Categories {
		if !hasCode(p.Codes, category.Code) {
			return false
		}
	}
	if len(f.Difficulties) > 0 && !containsString(f.Difficulties, p.Difficulty(len(c.Puzzles))) {
		return false
	}
	if f.MinLead > 0 && p.Lead2 < f.MinLead {
		return false
	}
	if f.MaxLead > 0 && p.Lead2 > f.MaxLead {
		return false
	}
	if f.MinTrail > 0 && p.Trail2 < f.MinTrail {
		return false
	}
	if f.MaxTrail > 0 && p.Trail2 > f.MaxTrail {
		return false
	}
	if f.Text != "" && !strings.Contains(strings.ToLower(p.Title), strings.ToLower(f.Text)) {
		return false
	}
	if f.Status != StatusAny {
		solved := f.Solved[p.Key()]
		if f.Status == StatusSolved && !solved {
			return false
		}
		if f.Status == StatusUnsolved && solved {
			return false
		}
	}
	return true
}

// Select returns the puzzles matching the query, in the requested order.
func (c *Catalog) Select(q Query) []*Puzzle {
	matched := make([]*Puzzle, 0, len(c.Puzzles))
	for _, puzzle := range c.Puzzles {
		if q.match(c, puzzle) {
			matched = append(matched, puzzle)
		}
	}
	if q.Random {
		r := q.Rand
		if r == nil {
			r = rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
		}
		r.Shuffle(len(matched), func(i, j int) { matched[i], matched[j] = matched[j], matched[i] })
	} else {
		less := comparator(q.Sort, len(c.Puzzles))
		sort.SliceStable(matched, func(i, j int) bool { return less(matched[i], matched[j]) })
		if q.Reverse {
			for i, j := 0, len(matched)-1; i < j; i, j = i+1, j-1 {
				matched[i], matched[j] = matched[j], matched[i]
			}
		}
	}
	if q.Limit > 0 && len(matched) > q.Limit {
		matched = matched[:q.Limit]
	}
	return matched
}

// comparator returns a strict weak ordering for a sort key. Every comparator
// falls back to year then day so equal keys are always deterministic.
func comparator(key SortKey, total int) func(a, b *Puzzle) bool {
	byYear := func(a, b *Puzzle) bool {
		if a.Year != b.Year {
			return a.Year < b.Year
		}
		return a.Day < b.Day
	}
	switch key {
	case SortByRank:
		return func(a, b *Puzzle) bool {
			if a.Rank != b.Rank {
				return a.Rank < b.Rank
			}
			return byYear(a, b)
		}
	case SortByLead:
		return func(a, b *Puzzle) bool {
			if a.Lead2 != b.Lead2 {
				return a.Lead2 < b.Lead2
			}
			return byYear(a, b)
		}
	case SortByTrail:
		return func(a, b *Puzzle) bool {
			if a.Trail2 != b.Trail2 {
				return a.Trail2 < b.Trail2
			}
			return byYear(a, b)
		}
	case SortByComments:
		return func(a, b *Puzzle) bool {
			if a.Comments != b.Comments {
				return a.Comments < b.Comments
			}
			return byYear(a, b)
		}
	case SortByDesc:
		return func(a, b *Puzzle) bool {
			if totalDesc(a) != totalDesc(b) {
				return totalDesc(a) < totalDesc(b)
			}
			return byYear(a, b)
		}
	case SortByLOC:
		return func(a, b *Puzzle) bool {
			if totalLOC(a) != totalLOC(b) {
				return totalLOC(a) < totalLOC(b)
			}
			return byYear(a, b)
		}
	default:
		return byYear
	}
}

func totalDesc(p *Puzzle) int { return p.DescPart1 + p.DescPart2 }

func totalLOC(p *Puzzle) int { return p.LOCPart1 + p.LOCPart2 }

func containsInt(values []int, want int) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func hasCode(codes []string, want string) bool {
	for _, code := range codes {
		if code == want {
			return true
		}
	}
	return false
}
