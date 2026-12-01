package catalog

import (
	"math"
	"sort"
	"strings"
	"time"
)

// Share of the final score contributed by each signal. Categories carry the
// most weight because they describe what the problem is about; the time and
// size signals only refine the ordering within a topic match.
const (
	weightTags       = 0.60
	weightDifficulty = 0.25
	weightShape      = 0.15
)

// Match is one suggested puzzle and why it was suggested.
type Match struct {
	Puzzle  *Puzzle
	Score   float64
	Reasons []string
}

// SimilarOptions controls a similarity search.
type SimilarOptions struct {
	// Limit caps the number of matches. Zero returns every candidate.
	Limit int
	// Exclude skips puzzles by Puzzle.Key, typically the already-solved ones.
	Exclude map[string]bool
	// Filter narrows the candidate pool before scoring.
	Filter *Filter
}

// Similar ranks the puzzles most like seed. The seed itself is always
// excluded. Results are ordered by score, then chronologically.
func (c *Catalog) Similar(seed *Puzzle, opts SimilarOptions) []Match {
	matches := make([]Match, 0, len(c.Puzzles))
	for _, candidate := range c.Puzzles {
		if candidate == seed {
			continue
		}
		if opts.Exclude[candidate.Key()] {
			continue
		}
		if opts.Filter != nil && !opts.Filter.match(c, candidate) {
			continue
		}
		score, reasons := c.score(seed, candidate)
		matches = append(matches, Match{Puzzle: candidate, Score: score, Reasons: reasons})
	}
	sort.SliceStable(matches, func(i, j int) bool {
		if math.Abs(matches[i].Score-matches[j].Score) > 1e-9 {
			return matches[i].Score > matches[j].Score
		}
		if matches[i].Puzzle.Year != matches[j].Puzzle.Year {
			return matches[i].Puzzle.Year < matches[j].Puzzle.Year
		}
		return matches[i].Puzzle.Day < matches[j].Puzzle.Day
	})
	if opts.Limit > 0 && len(matches) > opts.Limit {
		matches = matches[:opts.Limit]
	}
	return matches
}

// Recommendation groups the best suggestions for one solved puzzle.
type Recommendation struct {
	Seed    *Puzzle
	Matches []Match
}

// Recommend runs a similarity search from every seed and picks the best
// unsolved suggestions, listing each suggestion once under the seed it matches
// best. Seeds should be ordered the way they were solved; the caller decides.
func (c *Catalog) Recommend(seeds []*Puzzle, opts SimilarOptions) []Recommendation {
	perSeed := opts.Limit
	if perSeed <= 0 {
		perSeed = 3
	}
	taken := make(map[string]bool, len(opts.Exclude))
	for key, solved := range opts.Exclude {
		if solved {
			taken[key] = true
		}
	}
	out := make([]Recommendation, 0, len(seeds))
	for _, seed := range seeds {
		matches := c.Similar(seed, SimilarOptions{Exclude: taken, Filter: opts.Filter})
		var picked []Match
		for _, match := range matches {
			if len(picked) == perSeed {
				break
			}
			picked = append(picked, match)
			taken[match.Puzzle.Key()] = true
		}
		if len(picked) > 0 {
			out = append(out, Recommendation{Seed: seed, Matches: picked})
		}
	}
	return out
}

func (c *Catalog) score(seed, candidate *Puzzle) (float64, []string) {
	tagScore, shared := c.tagSimilarity(seed, candidate)
	difficultyScore := timeProximity(seed.Lead2, candidate.Lead2)
	shape := shapeScore(seed, candidate)

	score := weightTags*tagScore + weightDifficulty*difficultyScore + weightShape*shape

	reasons := make([]string, 0, 2)
	if len(shared) > 0 {
		reasons = append(reasons, "shares "+joinNames(shared, 3))
	} else {
		reasons = append(reasons, "no shared categories")
	}
	switch {
	case difficultyScore >= 0.8 && shape >= 0.7:
		reasons = append(reasons, "nearly the same size and solve time")
	case difficultyScore >= 0.8:
		reasons = append(reasons, "nearly the same solve time")
	case shape >= 0.85:
		reasons = append(reasons, "nearly the same problem size")
	}
	return score, reasons
}

// tagSimilarity is a weighted Jaccard index over the category sets. Weights
// come from tag rarity, so a shared "Reverse Engineering" outranks a shared
// "Grids".
func (c *Catalog) tagSimilarity(seed, candidate *Puzzle) (float64, []*Category) {
	if len(seed.Codes) == 0 || len(candidate.Codes) == 0 {
		return 0, nil
	}
	var union, shared float64
	var sharedNames []*Category
	for _, code := range seed.Codes {
		weight := c.TagWeight(code)
		union += weight
		if hasCode(candidate.Codes, code) {
			shared += weight
			if category, ok := c.byCode[code]; ok {
				sharedNames = append(sharedNames, category)
			}
		}
	}
	for _, code := range candidate.Codes {
		if !hasCode(seed.Codes, code) {
			union += c.TagWeight(code)
		}
	}
	if union == 0 {
		return 0, nil
	}
	return shared / union, sharedNames
}

// timeProximity maps two durations to 0..1 on a log scale. Doubling a short
// time is a big deal; doubling a long one is not.
func timeProximity(a, b time.Duration) float64 {
	if a <= 0 || b <= 0 {
		return 0
	}
	return logProximity(float64(a), float64(b), 2.5) // about 12x apart scores zero
}

// shapeScore compares how much reading and typing a puzzle needs.
func shapeScore(a, b *Puzzle) float64 {
	desc := logProximity(
		float64(a.DescPart1+a.DescPart2)+200,
		float64(b.DescPart1+b.DescPart2)+200,
		1.5,
	)
	locA, locB := totalLOC(a), totalLOC(b)
	if locA == 0 || locB == 0 {
		return desc
	}
	loc := logProximity(float64(locA)+10, float64(locB)+10, 1.5)
	return 0.5*desc + 0.5*loc
}

func logProximity(a, b, cap float64) float64 {
	if a <= 0 || b <= 0 {
		return 0
	}
	delta := math.Abs(math.Log(a) - math.Log(b))
	if delta >= cap {
		return 0
	}
	return 1 - delta/cap
}

func joinNames(categories []*Category, max int) string {
	names := make([]string, 0, len(categories))
	for i, category := range categories {
		if i == max {
			names = append(names, "and more")
			break
		}
		names = append(names, category.Name)
	}
	return strings.Join(names, ", ")
}
