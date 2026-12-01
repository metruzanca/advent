package cmd

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/metruzanca/advent/internal/catalog"
	"github.com/metruzanca/advent/internal/config"
	"github.com/metruzanca/advent/internal/ui"
)

func TestExpandYears(t *testing.T) {
	cases := []struct {
		in   []string
		want []int
	}{
		{nil, nil},
		{[]string{"2019"}, []int{2019}},
		{[]string{"2019", "2019"}, []int{2019}},
		{[]string{"2018-2020"}, []int{2018, 2019, 2020}},
		{[]string{"2020-2018"}, []int{2018, 2019, 2020}},
		{[]string{"2020", "2015-2016"}, []int{2015, 2016, 2020}},
		{[]string{"", " 2017 "}, []int{2017}},
	}
	for _, tc := range cases {
		got, err := expandYears(tc.in)
		if err != nil {
			t.Fatalf("expandYears(%v): %v", tc.in, err)
		}
		if len(got) != len(tc.want) {
			t.Fatalf("expandYears(%v) = %v, want %v", tc.in, got, tc.want)
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Fatalf("expandYears(%v) = %v, want %v", tc.in, got, tc.want)
			}
		}
	}

	for _, bad := range []string{"nope", "20x9", "2019-", "1-2-3"} {
		if _, err := expandYears([]string{bad}); err == nil {
			t.Errorf("expandYears(%q) should fail", bad)
		}
	}
	if _, err := expandYears([]string{"2014"}); err == nil {
		t.Error("expandYears(2014) should fail")
	}
}

func TestParsePuzzleArgs(t *testing.T) {
	for _, tc := range []struct {
		args []string
		year int
		day  int
	}{
		{[]string{"2019/14"}, 2019, 14},
		{[]string{"2019", "14"}, 2019, 14},
		{[]string{" 2019 ", " 14 "}, 2019, 14},
	} {
		year, day, err := parsePuzzleArgs(tc.args)
		if err != nil {
			t.Fatalf("parsePuzzleArgs(%v): %v", tc.args, err)
		}
		if year != tc.year || day != tc.day {
			t.Fatalf("parsePuzzleArgs(%v) = %d/%d, want %d/%d", tc.args, year, day, tc.year, tc.day)
		}
	}
	for _, bad := range [][]string{{"2019"}, {"20x9/14"}, {"2019/one"}, {"2019", "fourteen"}} {
		if _, _, err := parsePuzzleArgs(bad); err == nil {
			t.Errorf("parsePuzzleArgs(%v) should fail", bad)
		}
	}
}

func TestFilterFlagsBuild(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatalf("catalog: %v", err)
	}
	solved := map[string]bool{"2021/15": true}

	filter, err := (&filterFlags{
		categories:   []string{"bfs", "grids"},
		years:        []string{"2018-2020"},
		days:         []int{12},
		difficulties: []string{"EASY"},
		maxLead:      10 * time.Minute,
		solved:       true,
	}).build(cat, solved)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if len(filter.Categories) != 2 {
		t.Fatalf("categories = %d, want 2", len(filter.Categories))
	}
	if len(filter.Years) != 3 || filter.Years[0] != 2018 {
		t.Fatalf("years = %v", filter.Years)
	}
	if filter.Status != catalog.StatusSolved || !filter.Solved["2021/15"] {
		t.Fatalf("status = %v solved = %v", filter.Status, filter.Solved)
	}
	if filter.Difficulties[0] != "easy" {
		t.Fatalf("difficulties = %v", filter.Difficulties)
	}
	if filter.MaxLead != 10*time.Minute {
		t.Fatalf("max lead = %v", filter.MaxLead)
	}

	bad := []filterFlags{
		{categories: []string{"nope"}},
		{years: []string{"2026"}},
		{difficulties: []string{"extreme"}},
		{days: []int{26}},
		{minLead: time.Hour, maxLead: time.Minute},
		{solved: true, unsolved: true},
	}
	for i, flags := range bad {
		if _, err := flags.build(cat, solved); err == nil {
			t.Errorf("case %d should fail", i)
		}
	}
	if _, err := (&filterFlags{solved: true}).build(cat, nil); err == nil {
		t.Error("--solved with no project should fail")
	}
}

func TestBrowseQuerySort(t *testing.T) {
	if _, err := (&filterFlags{sortKey: "nope"}).query(catalog.Filter{}); err == nil {
		t.Fatal("unknown sort should fail")
	}
	q, err := (&filterFlags{sortKey: "lead", reverse: true, random: false}).query(catalog.Filter{})
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	if q.Sort != catalog.SortByLead || !q.Reverse {
		t.Fatalf("query = %+v", q)
	}
}

func TestSolvedAndStarCounts(t *testing.T) {
	cfg := config.New()
	cfg.SetResult(2021, 15, 1, "a")
	cfg.SetResult(2021, 15, 2, "b")
	cfg.SetResult(2024, 3, 1, "c")

	solved := solvedSet(cfg)
	if !solved["2021/15"] || !solved["2024/3"] || len(solved) != 2 {
		t.Fatalf("solved = %v", solved)
	}
	stars := starCounts(cfg)
	if stars["2021/15"] != 2 || stars["2024/3"] != 1 {
		t.Fatalf("stars = %v", stars)
	}
	if got := savedStars(cfg, 2021, 15); got != 2 {
		t.Fatalf("savedStars = %d, want 2", got)
	}
	if got := savedStars(cfg, 2019, 14); got != 0 {
		t.Fatalf("savedStars for unsolved = %d, want 0", got)
	}
}

func TestTableAlignment(t *testing.T) {
	u := ui.New(&bytes.Buffer{}, &bytes.Buffer{}, ui.Never)
	var out bytes.Buffer
	tbl := &table{
		headers:   []string{"YEAR", "TITLE"},
		maxWidths: []int{0, 6},
	}
	tbl.add(plain("2015"), plain("short"))
	tbl.add(plain("2021"), plain("a much longer title"))
	tbl.render(u, &out)

	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("rendered %d lines, want 3", len(lines))
	}
	for _, line := range lines {
		if strings.HasSuffix(line, " ") {
			t.Errorf("line has trailing whitespace: %q", line)
		}
	}
	// The capped title column must truncate with an ellipsis.
	if !strings.Contains(lines[2], "…") {
		t.Errorf("long title was not truncated: %q", lines[2])
	}
	if !strings.HasPrefix(lines[2], "2021  a muc") {
		t.Errorf("unexpected alignment: %q", lines[2])
	}
}

func TestTableLayoutFitsTerminal(t *testing.T) {
	tbl := &table{
		headers:   []string{"YEAR", "TITLE", "TAGS"},
		maxWidths: []int{0, 0, 0},
	}
	tbl.add(plain("2021"), plain("Hydrothermal Venture"), plain("spatial, grids, scaling"))
	tbl.add(plain("2015"), plain("Perfectly Spherical Houses in a Vacuum"), plain("grids"))

	natural := tbl.layout(0)
	if natural[1] != len("Perfectly Spherical Houses in a Vacuum") {
		t.Fatalf("natural title width = %d", natural[1])
	}

	const available = 50
	widths := tbl.layout(available)
	total := 2 * (len(widths) - 1)
	for _, width := range widths {
		total += width
	}
	if total > available {
		t.Fatalf("layout %v totals %d, want <= %d", widths, total, available)
	}
	for i, width := range widths {
		if width < minColumnWidth && natural[i] > minColumnWidth {
			t.Fatalf("column %d shrank to %d, below the %d minimum", i, width, minColumnWidth)
		}
	}
}

func TestWrap(t *testing.T) {
	lines := wrap("one two three four five", 9)
	for _, line := range lines {
		if len(line) > 9 {
			t.Fatalf("line %q is longer than 9", line)
		}
	}
	if strings.Join(lines, " ") != "one two three four five" {
		t.Fatalf("wrap lost words: %v", lines)
	}
	if got := wrap("", 10); got != nil {
		t.Fatalf("wrap of empty = %v", got)
	}
}

func TestNotInCatalogMessage(t *testing.T) {
	err := notInCatalog(2026, 1)
	if !strings.Contains(err.Error(), "not in the catalog yet") {
		t.Fatalf("2026 message = %v", err)
	}
	err = notInCatalog(2014, 1)
	if !strings.Contains(err.Error(), "not in the catalog") {
		t.Fatalf("2014 message = %v", err)
	}
}
