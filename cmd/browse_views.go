package cmd

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/spf13/cobra"

	"github.com/metruzanca/advent/internal/catalog"
	"github.com/metruzanca/advent/internal/ui"
)

var browseCategoriesLimit int

var browseCategoriesCmd = &cobra.Command{
	Use:   "categories [category]",
	Short: "List categories, or show one category's rubric and puzzles",
	Example: `  advent browse categories
  advent browse categories grids
  advent browse categories --limit 0 bfs`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cat, err := catalog.Load()
		if err != nil {
			return err
		}
		u := commandUI(cmd)
		if len(args) == 0 {
			t := &table{headers: []string{"NAME", "SLUG", "PUZZLES"}}
			for _, category := range cat.Categories {
				t.add(plain(category.Name), plain(category.Slug), plain(fmt.Sprint(cat.Count(category))))
			}
			t.render(u, u.Out)
			fmt.Fprintf(u.Out, "\n%s\n", u.StyleOut(ui.Dim,
				"advent browse categories <slug> for the rubric and its puzzles; any alias works with --category"))
			return nil
		}
		category, ok := cat.Category(args[0])
		if !ok {
			return fmt.Errorf("unknown category %q; run `advent browse categories` to list them", args[0])
		}
		fmt.Fprintf(u.Out, "%s %s\n", u.StyleOut(ui.Header, category.Name), u.StyleOut(ui.Dim, "(alias: "+category.Slug+")"))
		for _, line := range wrap(category.Rubric, 88) {
			fmt.Fprintf(u.Out, "  %s\n", line)
		}
		fmt.Fprintf(u.Out, "\n%s\n", u.StyleOut(ui.Dim,
			fmt.Sprintf("%d puzzles, easiest first by first-ten part two time", cat.Count(category))))

		members := cat.Members(category)
		shown := members
		if browseCategoriesLimit > 0 && len(shown) > browseCategoriesLimit {
			shown = shown[:browseCategoriesLimit]
		}
		t := &table{
			headers:   []string{"#", "YEAR", "DAY", "TITLE", "LEAD", "TRAIL", "DIFFICULTY"},
			maxWidths: []int{0, 0, 0, 44, 0, 0, 0},
		}
		for i, puzzle := range shown {
			bucket := puzzle.Difficulty(len(cat.Puzzles))
			t.add(
				plain(fmt.Sprint(i+1)),
				plain(fmt.Sprint(puzzle.Year)),
				plain(fmt.Sprintf("%02d", puzzle.Day)),
				plain(puzzle.Title),
				plain(catalog.FormatDuration(puzzle.Lead2)),
				plain(catalog.FormatDuration(puzzle.Trail2)),
				styled(bucket, difficultyStyle(bucket)),
			)
		}
		t.render(u, u.Out)
		if len(shown) < len(members) {
			fmt.Fprintf(u.Out, "%s\n", u.StyleOut(ui.Dim,
				fmt.Sprintf("showing %d of %d; --limit 0 for all", len(shown), len(members))))
		}
		return nil
	},
}

var (
	browseYearsSortFlag    string
	browseYearsReverseFlag bool
)

var browseYearsCmd = &cobra.Command{
	Use:   "years",
	Short: "Rank the event years by time, size, and tag totals",
	Long: `Rank the event years by time, size, and tag totals.

2025 was a twelve-day season, so its totals are smaller than the rest and
are not directly comparable.`,
	Example: `  advent browse years
  advent browse years --sort lead
  advent browse years --sort jump --reverse`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, _ []string) error {
		cat, err := catalog.Load()
		if err != nil {
			return err
		}
		stats := cat.Stats()
		less, err := yearComparator(browseYearsSortFlag)
		if err != nil {
			return err
		}
		sort.SliceStable(stats, func(i, j int) bool { return less(&stats[i], &stats[j]) })
		if browseYearsReverseFlag {
			for i, j := 0, len(stats)-1; i < j; i, j = i+1, j-1 {
				stats[i], stats[j] = stats[j], stats[i]
			}
		}
		u := commandUI(cmd)
		t := &table{headers: []string{
			"YEAR", "PUZZLES", "PART 1 LEAD", "PART 2 LEAD", "PART 2 TRAIL", "P1->P2 JUMP", "DESC CHARS", "TAGS", "COMMENTS",
		}}
		for _, year := range stats {
			t.add(
				plain(fmt.Sprint(year.Year)),
				plain(fmt.Sprint(year.Puzzles)),
				plain(catalog.FormatDuration(year.Lead1)),
				plain(catalog.FormatDuration(year.Lead2)),
				plain(catalog.FormatDuration(year.Trail2)),
				plain("+"+catalog.FormatDuration(year.Jump())),
				plain(fmt.Sprint(year.DescChars)),
				plain(fmt.Sprint(year.Tags)),
				plain(fmt.Sprint(year.Comments)),
			)
		}
		t.render(u, u.Out)
		fmt.Fprintf(u.Out, "\n%s\n", u.StyleOut(ui.Dim,
			"lead and trail are sums of per-puzzle averages, not total solve time for a person"))
		return nil
	},
}

func yearComparator(key string) (func(a, b *catalog.YearStats) bool, error) {
	byYear := func(a, b *catalog.YearStats) bool { return a.Year < b.Year }
	switch strings.ToLower(strings.TrimSpace(key)) {
	case "", "year":
		return byYear, nil
	case "lead":
		return func(a, b *catalog.YearStats) bool { return a.Lead2 < b.Lead2 }, nil
	case "jump":
		return func(a, b *catalog.YearStats) bool { return a.Jump() < b.Jump() }, nil
	case "trail":
		return func(a, b *catalog.YearStats) bool { return a.Trail2 < b.Trail2 }, nil
	case "desc":
		return func(a, b *catalog.YearStats) bool { return a.DescChars < b.DescChars }, nil
	case "loc":
		return func(a, b *catalog.YearStats) bool { return a.LOC < b.LOC }, nil
	case "tags":
		return func(a, b *catalog.YearStats) bool { return a.Tags < b.Tags }, nil
	case "comments":
		return func(a, b *catalog.YearStats) bool { return a.Comments < b.Comments }, nil
	case "puzzles":
		return func(a, b *catalog.YearStats) bool { return a.Puzzles < b.Puzzles }, nil
	default:
		return nil, errors.New("unknown sort " + key + "; expected year, lead, jump, trail, desc, loc, tags, comments, or puzzles")
	}
}

func init() {
	browseCategoriesCmd.Flags().IntVarP(&browseCategoriesLimit, "limit", "n", 100, "maximum puzzles to list (0 for all)")
	browseYearsCmd.Flags().StringVar(&browseYearsSortFlag, "sort", "year", "sort by: year, lead, jump, trail, desc, loc, tags, comments, puzzles")
	browseYearsCmd.Flags().BoolVarP(&browseYearsReverseFlag, "reverse", "r", false, "reverse the sort order")
}
