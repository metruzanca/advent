package cmd

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/metruzanca/advent/internal/catalog"
	"github.com/metruzanca/advent/internal/config"
	"github.com/metruzanca/advent/internal/ui"
)

var browseSimilarCmd = &cobra.Command{
	Use:   "similar [<year> <day>]",
	Short: "Find puzzles similar to one you pick, or to everything you solved",
	Long: `Rank the catalog by how much each puzzle resembles a seed.

Score is 60% shared categories (rarer categories count for more), 25% how
alike the leading solve times are, and 15% how similar the problem size is.
The rest of the filters narrow the candidate pool, so
"advent browse similar 2019/14 --max-lead 10m" asks for something like
Space Stoichiometry but quicker.

With --solved, every puzzle that has a saved answer in advent.toml is used
as a seed. Puzzles you have already solved are never suggested.`,
	Example: `  advent browse similar 2021/15
  advent browse similar 2024/06 --limit 10
  advent browse similar --solved
  advent browse similar 2019/14 --category grids --new`,
	Args: cobra.MaximumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		cat, err := catalog.Load()
		if err != nil {
			return err
		}
		u := commandUI(cmd)
		root, cfg, haveProject, err := loadProjectOptional()
		if err != nil {
			return err
		}
		var solved map[string]bool
		if haveProject {
			solved = solvedSet(cfg)
		}
		filter, err := browseSimilarFlags.build(cat, solved)
		if err != nil {
			return err
		}
		switch {
		case len(args) == 0 && !browseSimilarSolved:
			return errors.New("pass a puzzle (<year> <day>) or --solved to use your saved answers as seeds")
		case browseSimilarSolved:
			return runSolvedSimilar(cmd, u, cat, filter, haveProject, root, cfg)
		}
		year, day, err := parsePuzzleArgs(args)
		if err != nil {
			return err
		}
		seed, ok := cat.Lookup(year, day)
		if !ok {
			return notInCatalog(year, day)
		}
		matches := cat.Similar(seed, catalog.SimilarOptions{
			Limit:   browseSimilarFlags.limit,
			Exclude: solved,
			Filter:  &filter,
		})
		printSeed(u, seed)
		if len(matches) == 0 {
			fmt.Fprintf(u.Out, "  %s\n", u.StyleOut(ui.Warning, "no similar puzzles match the remaining filters"))
			return nil
		}
		printMatches(u, matches)
		fmt.Fprintf(u.Out, "\n%s\n", u.StyleOut(ui.Dim,
			fmt.Sprintf("advent browse new --year %d --day %d to scaffold the best match", matches[0].Puzzle.Year, matches[0].Puzzle.Day)))
		if browseSimilarNew {
			return scaffoldSimilar(cmd, u, root, cfg, haveProject, matches[0].Puzzle)
		}
		return nil
	},
}

func runSolvedSimilar(cmd *cobra.Command, u *ui.UI, cat *catalog.Catalog, filter catalog.Filter, haveProject bool, root string, cfg config.Config) error {
	if !haveProject {
		return errors.New("advent browse similar --solved needs an advent.toml; run from a project made with `advent init`")
	}
	solved := solvedSet(cfg)
	if len(solved) == 0 {
		return errors.New("no solved puzzles found; save an answer with `advent run --save` first")
	}
	seeds := make([]*catalog.Puzzle, 0, len(solved))
	for key := range solved {
		year, day, err := parsePuzzleArgs([]string{key})
		if err != nil {
			continue
		}
		if puzzle, ok := cat.Lookup(year, day); ok {
			seeds = append(seeds, puzzle)
		}
	}
	if len(seeds) == 0 {
		return fmt.Errorf("none of the %d solved days are in the catalog; it covers %d-%d",
			len(solved), cat.Years[0], cat.Years[len(cat.Years)-1])
	}
	sort.Slice(seeds, func(i, j int) bool {
		if seeds[i].Year != seeds[j].Year {
			return seeds[i].Year < seeds[j].Year
		}
		return seeds[i].Day < seeds[j].Day
	})
	recommendations := cat.Recommend(seeds, catalog.SimilarOptions{
		Limit:   browseSimilarFlags.limit,
		Exclude: solved,
		Filter:  &filter,
	})
	if len(recommendations) == 0 {
		fmt.Fprintf(u.Out, "%s\n", u.StyleOut(ui.Warning, "no unsolved puzzles match the remaining filters"))
		return nil
	}
	if browseSimilarNew {
		return scaffoldSimilar(cmd, u, root, cfg, haveProject, recommendations[0].Matches[0].Puzzle)
	}
	for i, recommendation := range recommendations {
		if i > 0 {
			fmt.Fprintln(u.Out)
		}
		fmt.Fprintf(u.Out, "%s\n", u.StyleOut(ui.Header,
			fmt.Sprintf("from %s %s", recommendation.Seed.Key(), recommendation.Seed.Title)))
		printMatches(u, recommendation.Matches)
	}
	fmt.Fprintf(u.Out, "\n%s\n", u.StyleOut(ui.Dim,
		fmt.Sprintf("%d seeds, %d suggestions; advent browse new --unsolved --random to start one",
			len(seeds), countMatches(recommendations))))
	return nil
}

func countMatches(recommendations []catalog.Recommendation) int {
	total := 0
	for _, recommendation := range recommendations {
		total += len(recommendation.Matches)
	}
	return total
}

func printSeed(u *ui.UI, seed *catalog.Puzzle) {
	tags := make([]string, 0, len(seed.Categories))
	for _, category := range seed.Categories {
		tags = append(tags, category.Slug)
	}
	fmt.Fprintf(u.Out, "%s %s  %s  %s\n",
		u.StyleOut(ui.Header, seed.Key()),
		u.StyleOut(ui.Bold, seed.Title),
		u.StyleOut(ui.Dim, catalog.FormatDuration(seed.Lead2)),
		u.StyleOut(ui.Dim, strings.Join(tags, ", ")),
	)
}

func printMatches(u *ui.UI, matches []catalog.Match) {
	t := &table{
		headers:   []string{"YEAR", "DAY", "TITLE", "LEAD", "MATCH", "WHY"},
		maxWidths: []int{0, 0, 38, 0, 0, 62},
	}
	for _, match := range matches {
		t.add(
			plain(strconv.Itoa(match.Puzzle.Year)),
			plain(fmt.Sprintf("%02d", match.Puzzle.Day)),
			plain(match.Puzzle.Title),
			plain(catalog.FormatDuration(match.Puzzle.Lead2)),
			styled(fmt.Sprintf("%3.0f%%", match.Score*100), scoreStyle(match.Score)),
			plain(strings.Join(match.Reasons, "; ")),
		)
	}
	t.render(u, u.Out)
}

func scoreStyle(score float64) ui.Style {
	switch {
	case score >= 0.75:
		return ui.Success
	case score >= 0.5:
		return ui.Plain
	default:
		return ui.Dim
	}
}

func scaffoldSimilar(cmd *cobra.Command, u *ui.UI, root string, cfg config.Config, haveProject bool, puzzle *catalog.Puzzle) error {
	if !haveProject {
		return errors.New("--new needs an advent.toml; run from a project made with `advent init`")
	}
	langs, err := config.ResolveLanguages(cfg, browseNewLangs)
	if err != nil {
		return err
	}
	fmt.Fprintf(u.Out, "\n%s %s\n", u.StyleOut(ui.Dim, "problem"), puzzle.URL())
	return scaffoldPuzzle(cmd.Context(), root, cfg, langs, u, puzzle)
}
