package catalog

import (
	"strings"
	"testing"
	"time"

	"math/rand/v2"
)

func load(t *testing.T) *Catalog {
	t.Helper()
	c, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return c
}

func TestLoadShape(t *testing.T) {
	c := load(t)
	if got, want := len(c.Puzzles), 262; got != want {
		t.Fatalf("puzzles = %d, want %d", got, want)
	}
	if got, want := len(c.Categories), 22; got != want {
		t.Fatalf("categories = %d, want %d", got, want)
	}
	if got, want := len(c.Years), 11; got != want {
		t.Fatalf("years = %d, want %d", got, want)
	}
	if c.Years[0] != 2015 || c.Years[len(c.Years)-1] != 2025 {
		t.Fatalf("year range = %d..%d, want 2015..2025", c.Years[0], c.Years[len(c.Years)-1])
	}

	ranks := make(map[int]bool, len(c.Puzzles))
	for _, puzzle := range c.Puzzles {
		if puzzle.Lead2 <= 0 {
			t.Fatalf("%s has no part two time", puzzle.Key())
		}
		if len(puzzle.Codes) == 0 {
			t.Fatalf("%s has no categories", puzzle.Key())
		}
		if len(puzzle.Codes) != len(puzzle.Categories) {
			t.Fatalf("%s has %d codes but %d categories", puzzle.Key(), len(puzzle.Codes), len(puzzle.Categories))
		}
		if ranks[puzzle.Rank] {
			t.Fatalf("duplicate rank %d", puzzle.Rank)
		}
		ranks[puzzle.Rank] = true
		if puzzle.ThreadURL == "" {
			t.Fatalf("%s has no megathread link", puzzle.Key())
		}
	}
	if len(ranks) != len(c.Puzzles) {
		t.Fatalf("ranks cover %d puzzles, want %d", len(ranks), len(c.Puzzles))
	}
}

func TestCategoryCounts(t *testing.T) {
	c := load(t)
	want := map[string]int{
		"Warm": 25, "Gram": 24, "Str": 25, "Math": 33, "Sptl": 18,
		"Img": 10, "Cell": 21, "Grid": 57, "Grph": 21, "Path": 14,
		"BFS": 24, "DFS": 14, "Dyn": 12, "Memo": 28, "Opt": 54,
		"Log": 20, "Bit": 15, "VM": 20, "Rev": 9, "Sim": 36,
		"Inp": 16, "Scal": 27,
	}
	for code, count := range want {
		category, ok := c.Category(code)
		if !ok {
			t.Fatalf("category %q not found", code)
		}
		if got := c.Count(category); got != count {
			t.Errorf("%s (%s) count = %d, want %d", category.Name, code, got, count)
		}
	}
}

func TestCategoryResolution(t *testing.T) {
	c := load(t)
	cases := map[string]string{
		"BFS":                   "BFS",
		"bfs":                   "BFS",
		"Breadth-first Search":  "BFS",
		"breadth-first-search":  "BFS",
		"dijkstra":              "BFS",
		"dp":                    "Dyn",
		"dynamic programming":   "Dyn",
		"Grid":                  "Grid",
		"grids":                 "Grid",
		"image processing":      "Img",
		"reverse-engineering":   "Rev",
		"bit":                   "Bit",
		"virtual machines":      "VM",
		"scaling":               "Scal",
		"  WARMUP  ":            "Warm",
		"cellular automata":     "Cell",
		"cellular":              "Cell",
		"pathfinding":           "Path",
		"depth-first-search":    "DFS",
		"memoize":               "Memo",
		"optimization-problems": "",
	}
	for key, want := range cases {
		category, ok := c.Category(key)
		if want == "" {
			if ok {
				t.Errorf("Category(%q) resolved to %s, want no match", key, category.Code)
			}
			continue
		}
		if !ok {
			t.Errorf("Category(%q) not found, want %s", key, want)
			continue
		}
		if category.Code != want {
			t.Errorf("Category(%q) = %s, want %s", key, category.Code, want)
		}
	}
}

func TestLookupKnownPuzzle(t *testing.T) {
	c := load(t)
	puzzle, ok := c.Lookup(2021, 15)
	if !ok {
		t.Fatal("2021/15 not found")
	}
	if puzzle.Title != "Chiton" {
		t.Errorf("title = %q, want Chiton", puzzle.Title)
	}
	if got, want := puzzle.Lead2, 392*time.Second; got != want {
		t.Errorf("Lead2 = %v, want %v", got, want)
	}
	if got, want := puzzle.URL(), "https://adventofcode.com/2021/day/15"; got != want {
		t.Errorf("URL = %q, want %q", got, want)
	}
	if _, ok := c.Lookup(2026, 1); ok {
		t.Error("2026/1 should not be in the catalog")
	}
}

func TestMembersAreOrderedByLead(t *testing.T) {
	c := load(t)
	for _, category := range c.Categories {
		members := c.Members(category)
		if len(members) != c.Count(category) {
			t.Errorf("%s members = %d, count = %d", category.Code, len(members), c.Count(category))
		}
		for i := 1; i < len(members); i++ {
			if members[i-1].Lead2 > members[i].Lead2 {
				t.Errorf("%s members are not ordered by Lead2 at %s", category.Code, members[i].Key())
			}
		}
	}
}

func TestSelectFilters(t *testing.T) {
	c := load(t)
	grids, _ := c.Category("grids")
	bfs, _ := c.Category("bfs")

	got := c.Select(Query{Filter: Filter{Categories: []*Category{grids, bfs}}})
	if len(got) == 0 {
		t.Fatal("no puzzles match grids+bfs")
	}
	for _, puzzle := range got {
		if !hasCode(puzzle.Codes, "Grid") || !hasCode(puzzle.Codes, "BFS") {
			t.Fatalf("%s does not carry both categories", puzzle.Key())
		}
	}

	got = c.Select(Query{Filter: Filter{
		Years:   []int{2024},
		MaxLead: 2 * time.Minute,
	}})
	if len(got) == 0 {
		t.Fatal("no 2024 puzzles under two minutes")
	}
	for _, puzzle := range got {
		if puzzle.Year != 2024 || puzzle.Lead2 > 2*time.Minute {
			t.Fatalf("%s (%v) does not match the filter", puzzle.Key(), puzzle.Lead2)
		}
	}

	got = c.Select(Query{Filter: Filter{Text: "chiton"}})
	if len(got) != 1 || got[0].Key() != "2021/15" {
		t.Fatalf("text filter matched %d puzzles, want only 2021/15", len(got))
	}
}

func TestSelectSortAndLimit(t *testing.T) {
	c := load(t)
	got := c.Select(Query{Sort: SortByLead, Limit: 5})
	if len(got) != 5 {
		t.Fatalf("limited result = %d, want 5", len(got))
	}
	for i := 1; i < len(got); i++ {
		if got[i-1].Lead2 > got[i].Lead2 {
			t.Fatalf("lead ordering broken at %d", i)
		}
	}
	if got[0].Rank != 1 {
		t.Errorf("first by lead has rank %d, want 1", got[0].Rank)
	}

	reversed := c.Select(Query{Sort: SortByLead, Reverse: true, Limit: 5})
	if reversed[0].Rank != len(c.Puzzles) {
		t.Errorf("first reversed has rank %d, want %d", reversed[0].Rank, len(c.Puzzles))
	}

	// Ties must resolve chronologically so output is stable.
	a := c.Select(Query{Sort: SortByComments, Limit: 20})
	b := c.Select(Query{Sort: SortByComments, Limit: 20})
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("sort is not deterministic at %d", i)
		}
	}
}

func TestSelectRandomIsSeeded(t *testing.T) {
	c := load(t)
	one := c.Select(Query{Random: true, Limit: 5, Rand: rand.New(rand.NewPCG(1, 2))})
	two := c.Select(Query{Random: true, Limit: 5, Rand: rand.New(rand.NewPCG(1, 2))})
	if len(one) != 5 || len(two) != 5 {
		t.Fatalf("random result sizes = %d, %d", len(one), len(two))
	}
	for i := range one {
		if one[i] != two[i] {
			t.Fatalf("seeded random is not reproducible at %d", i)
		}
	}
}

func TestSelectStatus(t *testing.T) {
	c := load(t)
	solved := map[string]bool{"2021/15": true, "2024/6": true}

	got := c.Select(Query{Filter: Filter{Status: StatusSolved, Solved: solved}})
	if len(got) != 2 {
		t.Fatalf("solved = %d, want 2", len(got))
	}
	got = c.Select(Query{Filter: Filter{Status: StatusUnsolved, Solved: solved}, Limit: 10})
	for _, puzzle := range got {
		if solved[puzzle.Key()] {
			t.Fatalf("%s is solved but was returned as unsolved", puzzle.Key())
		}
	}
}

func TestDifficultyBuckets(t *testing.T) {
	c := load(t)
	seen := make(map[string]int)
	for _, puzzle := range c.Puzzles {
		bucket := puzzle.Difficulty(len(c.Puzzles))
		if !containsString(Difficulties, bucket) {
			t.Fatalf("%s has unknown bucket %q", puzzle.Key(), bucket)
		}
		seen[bucket]++
	}
	for _, bucket := range Difficulties {
		if seen[bucket] == 0 {
			t.Errorf("bucket %q is empty", bucket)
		}
	}
	quickest := c.Select(Query{Sort: SortByRank, Limit: 1})[0]
	if got := quickest.Difficulty(len(c.Puzzles)); got != DifficultyEasy {
		t.Errorf("quickest puzzle is %q, want easy", got)
	}
}

func TestSimilar(t *testing.T) {
	c := load(t)
	seed, _ := c.Lookup(2021, 15)
	matches := c.Similar(seed, SimilarOptions{Limit: 5})
	if len(matches) != 5 {
		t.Fatalf("matches = %d, want 5", len(matches))
	}
	for i, match := range matches {
		if match.Puzzle == seed {
			t.Fatal("seed was returned as its own match")
		}
		if match.Score <= 0 || match.Score > 1 {
			t.Errorf("%s score = %f, want 0..1", match.Puzzle.Key(), match.Score)
		}
		if len(match.Reasons) == 0 {
			t.Errorf("%s has no reasons", match.Puzzle.Key())
		}
		if i > 0 && matches[i-1].Score < match.Score {
			t.Fatalf("scores are not descending at %d", i)
		}
	}
	// Both are pure pathfinding on a weighted grid, so they must find each other.
	if got := matches[0].Puzzle.Key(); got != "2022/12" {
		t.Errorf("top match = %s, want 2022/12", got)
	}
	if !strings.Contains(strings.Join(matches[0].Reasons, " "), "Pathfinding") {
		t.Errorf("reasons = %v, want a shared category", matches[0].Reasons)
	}

	excluded := c.Similar(seed, SimilarOptions{Exclude: map[string]bool{"2022/12": true}})
	if excluded[0].Puzzle.Key() == "2022/12" {
		t.Error("exclude was not honored")
	}

	all := c.Similar(seed, SimilarOptions{})
	if len(all) != len(c.Puzzles)-1 {
		t.Errorf("unlimited matches = %d, want %d", len(all), len(c.Puzzles)-1)
	}
}

func TestRecommend(t *testing.T) {
	c := load(t)
	seedA, _ := c.Lookup(2024, 6)
	seedB, _ := c.Lookup(2021, 15)
	solved := map[string]bool{seedA.Key(): true, seedB.Key(): true}

	recs := c.Recommend([]*Puzzle{seedA, seedB}, SimilarOptions{Limit: 3, Exclude: solved})
	if len(recs) != 2 {
		t.Fatalf("recommendations = %d, want 2", len(recs))
	}
	seen := make(map[string]bool)
	for _, rec := range recs {
		if len(rec.Matches) != 3 {
			t.Errorf("seed %s got %d matches, want 3", rec.Seed.Key(), len(rec.Matches))
		}
		for _, match := range rec.Matches {
			key := match.Puzzle.Key()
			if solved[key] {
				t.Errorf("%s recommends an already solved puzzle %s", rec.Seed.Key(), key)
			}
			if seen[key] {
				t.Errorf("%s was recommended twice", key)
			}
			seen[key] = true
		}
	}
}

func TestFormatDuration(t *testing.T) {
	cases := map[time.Duration]string{
		0:                     "-",
		57 * time.Second:      "0:00:57",
		763 * time.Second:     "0:12:43",
		52126 * time.Second:   "14:28:46",
		8627111 * time.Second: "2396:25:11",
	}
	for in, want := range cases {
		if got := FormatDuration(in); got != want {
			t.Errorf("FormatDuration(%v) = %q, want %q", in, got, want)
		}
	}
}

func TestParseRejectsUnknownColumn(t *testing.T) {
	csvData := []byte("Year,Day,Title,Cmnts,Thread,P1Desc,P2Desc,P1Lead,P2Lead,P2Trail,P1LOC,P2LOC,Warm,Bogus\n" +
		"2015,1,Test,1,,1,1,1,1,1,1,1,X,Y\n")
	if _, err := parse(csvData, []*Category{{Code: "Warm", Name: "Warmups", Slug: "warmups"}}); err == nil {
		t.Fatal("expected an error for an unknown column")
	} else if !strings.Contains(err.Error(), "Bogus") {
		t.Fatalf("error = %v, want it to mention the column", err)
	}
}

func TestParseRejectsMissingColumn(t *testing.T) {
	csvData := []byte("Year,Day,Cmnts,Thread,P1Desc,P2Desc,P1Lead,P2Lead,P2Trail,P1LOC,P2LOC,Warm\n" +
		"2015,1,1,,1,1,1,1,1,1,1,X\n")
	if _, err := parse(csvData, []*Category{{Code: "Warm", Name: "Warmups", Slug: "warmups"}}); err == nil {
		t.Fatal("expected an error for the missing Title column")
	}
}

func TestParseRejectsBadRow(t *testing.T) {
	header := "Year,Day,Title,Cmnts,Thread,P1Desc,P2Desc,P1Lead,P2Lead,P2Trail,P1LOC,P2LOC,Warm\n"
	categories := []*Category{{Code: "Warm", Name: "Warmups", Slug: "warmups"}}
	for name, row := range map[string]string{
		"bad year":    "twenty,1,Test,1,,1,1,1,1,1,1,1,X\n",
		"bad day":     "2015,one,Test,1,,1,1,1,1,1,1,1,X\n",
		"no title":    "2015,1,,1,,1,1,1,1,1,1,1,X\n",
		"no part two": "2015,1,Test,1,,1,1,1,0,1,1,1,X\n",
	} {
		if _, err := parse([]byte(header+row), categories); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}
