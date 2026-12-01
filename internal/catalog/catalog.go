// Package catalog holds the embedded index of past Advent of Code puzzles:
// their titles, the categories each one belongs to, how long they took the
// leading solvers, and how big the problem and its solution are.
//
// The data ships inside the binary, so browsing works offline and outside an
// advent project.
package catalog

import (
	"embed"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"
)

//go:embed data/puzzles.csv data/categories.toml
var dataFS embed.FS

// Category is one of the authored topic tags. Codes are the short column names
// used by the source CSV; slugs are what users type.
type Category struct {
	Code    string   `toml:"code"`
	Name    string   `toml:"name"`
	Slug    string   `toml:"slug"`
	Aliases []string `toml:"aliases"`
	Rubric  string   `toml:"rubric"`
}

// Puzzle is one day of one year.
type Puzzle struct {
	Year  int
	Day   int
	Title string
	// Comments is the number of replies in the day's solution megathread.
	Comments  int
	ThreadURL string

	// DescPart1 and DescPart2 are the character counts of the two parts of the
	// problem statement, examples included.
	DescPart1 int
	DescPart2 int

	// LOCPart1 and LOCPart2 are the lines of code in the author's reference
	// solutions. Zero means unpublished.
	LOCPart1 int
	LOCPart2 int

	// Lead1 and Lead2 are the average seconds to solve part one and part two
	// for the first ten solvers. Trail2 is the average seconds for stars
	// 2491-2500 of part two, a proxy for what a competent latecomer needs.
	Lead1  time.Duration
	Lead2  time.Duration
	Trail2 time.Duration

	// Codes holds the category codes in canonical (categories.toml) order.
	Codes []string

	// Rank is the 1-based difficulty rank across every puzzle, ordered by
	// Lead2 (1 is quickest). Difficulty is derived from it.
	Rank       int
	Categories []*Category
}

// Difficulty buckets, derived from Rank quartiles.
const (
	DifficultyEasy   = "easy"
	DifficultyMedium = "medium"
	DifficultyHard   = "hard"
	DifficultyBrutal = "brutal"
)

// Difficulties lists the buckets easiest first.
var Difficulties = []string{DifficultyEasy, DifficultyMedium, DifficultyHard, DifficultyBrutal}

// Key is the "YYYY/DD" form used for maps and for `advent browse show`.
func (p *Puzzle) Key() string {
	return fmt.Sprintf("%d/%d", p.Year, p.Day)
}

// URL is the problem statement on adventofcode.com.
func (p *Puzzle) URL() string {
	return fmt.Sprintf("https://adventofcode.com/%d/day/%d", p.Year, p.Day)
}

// Difficulty reports the quantile bucket this puzzle falls in.
func (p *Puzzle) Difficulty(total int) string {
	if total <= 0 {
		return DifficultyEasy
	}
	switch {
	case p.Rank*4 <= total:
		return DifficultyEasy
	case p.Rank*2 <= total:
		return DifficultyMedium
	case p.Rank*4 <= total*3:
		return DifficultyHard
	default:
		return DifficultyBrutal
	}
}

// Catalog is the immutable, in-memory index over the embedded data.
type Catalog struct {
	Puzzles    []*Puzzle
	Categories []*Category
	Years      []int

	byKey  map[string]*Puzzle
	byCode map[string]*Category
	bySlug map[string]*Category
	byTag  map[string][]*Puzzle
	weight map[string]float64
}

// Load parses the embedded CSV and category metadata.
func Load() (*Catalog, error) {
	catData, err := dataFS.ReadFile("data/categories.toml")
	if err != nil {
		return nil, err
	}
	var wrapped struct {
		Categories []*Category `toml:"category"`
	}
	if err := toml.Unmarshal(catData, &wrapped); err != nil {
		return nil, fmt.Errorf("parse categories.toml: %w", err)
	}
	csvData, err := dataFS.ReadFile("data/puzzles.csv")
	if err != nil {
		return nil, err
	}
	return parse(csvData, wrapped.Categories)
}

func parse(csvData []byte, categories []*Category) (*Catalog, error) {
	c := &Catalog{
		Categories: categories,
		byKey:      make(map[string]*Puzzle),
		byCode:     make(map[string]*Category),
		bySlug:     make(map[string]*Category),
		byTag:      make(map[string][]*Puzzle),
	}
	for _, category := range categories {
		if category.Code == "" || category.Slug == "" || category.Name == "" {
			return nil, fmt.Errorf("category %q needs a code, name, and slug", category.Code)
		}
		if _, exists := c.byCode[category.Code]; exists {
			return nil, fmt.Errorf("duplicate category code %q", category.Code)
		}
		c.byCode[category.Code] = category
		for _, key := range append([]string{category.Code, category.Name, category.Slug}, category.Aliases...) {
			normalized := normalize(key)
			if existing, exists := c.bySlug[normalized]; exists && existing != category {
				return nil, fmt.Errorf("category key %q is claimed by both %s and %s", key, existing.Code, category.Code)
			}
			c.bySlug[normalized] = category
		}
	}

	rows, err := parseRows(csvData, categories, c.byCode)
	if err != nil {
		return nil, err
	}
	c.Puzzles = rows
	sort.Slice(c.Puzzles, func(i, j int) bool {
		if c.Puzzles[i].Year != c.Puzzles[j].Year {
			return c.Puzzles[i].Year < c.Puzzles[j].Year
		}
		return c.Puzzles[i].Day < c.Puzzles[j].Day
	})

	ranked := make([]*Puzzle, len(c.Puzzles))
	copy(ranked, c.Puzzles)
	sort.SliceStable(ranked, func(i, j int) bool { return ranked[i].Lead2 < ranked[j].Lead2 })
	for i, puzzle := range ranked {
		puzzle.Rank = i + 1
	}

	yearSet := make(map[int]bool)
	for _, puzzle := range c.Puzzles {
		c.byKey[puzzle.Key()] = puzzle
		yearSet[puzzle.Year] = true
		for _, code := range puzzle.Codes {
			c.byTag[code] = append(c.byTag[code], puzzle)
		}
	}
	for code := range c.byTag {
		members := c.byTag[code]
		sort.SliceStable(members, func(i, j int) bool { return members[i].Lead2 < members[j].Lead2 })
	}
	// Rarer tags say more about a puzzle than common ones, so similarity
	// weights each shared tag by how few puzzles carry it.
	c.weight = make(map[string]float64, len(c.byTag))
	for code, members := range c.byTag {
		if len(members) == 0 {
			continue
		}
		c.weight[code] = math.Log(1 + float64(len(c.Puzzles))/float64(len(members)))
	}
	for year := range yearSet {
		c.Years = append(c.Years, year)
	}
	sort.Ints(c.Years)
	return c, nil
}

// Lookup returns the puzzle for a year and day.
func (c *Catalog) Lookup(year, day int) (*Puzzle, bool) {
	p, ok := c.byKey[fmt.Sprintf("%d/%d", year, day)]
	return p, ok
}

// Category resolves a code, name, slug, or alias.
func (c *Catalog) Category(key string) (*Category, bool) {
	category, ok := c.bySlug[normalize(key)]
	return category, ok
}

// Members returns the puzzles tagged with a category, ordered by Lead2 the way
// the source guide orders them.
func (c *Catalog) Members(category *Category) []*Puzzle {
	return c.byTag[category.Code]
}

// Count reports how many puzzles carry a category.
func (c *Catalog) Count(category *Category) int {
	return len(c.byTag[category.Code])
}

// TagWeight is the rarity weight of a category: sharing a tag held by nine
// puzzles counts for much more than sharing one held by fifty-seven.
func (c *Catalog) TagWeight(code string) float64 {
	return c.weight[code]
}

// normalize folds the spellings users are likely to type into one key.
func normalize(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, "_", "-")
	s = strings.ReplaceAll(s, " ", "-")
	return s
}
