package cmd

import (
	"errors"
	"fmt"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"

	"github.com/metruzanca/advent/internal/catalog"
	"github.com/metruzanca/advent/internal/config"
	"github.com/metruzanca/advent/internal/ui"
)

// browseInteractive asks for categories and difficulty, prints the matches,
// and offers to scaffold one of them.
func browseInteractive(cmd *cobra.Command, u *ui.UI, cat *catalog.Catalog, root string, cfg config.Config, haveProject bool, stars map[string]int) error {
	var selectedCategories, selectedDifficulties []string

	categoryOptions := make([]huh.Option[string], 0, len(cat.Categories))
	for _, category := range cat.Categories {
		categoryOptions = append(categoryOptions, huh.NewOption(
			fmt.Sprintf("%-24s %3d puzzles", category.Name, cat.Count(category)), category.Slug))
	}
	difficultyOptions := make([]huh.Option[string], 0, len(catalog.Difficulties))
	for _, bucket := range catalog.Difficulties {
		difficultyOptions = append(difficultyOptions, huh.NewOption(bucket, bucket))
	}

	form := newForm(
		huh.NewGroup(
			huh.NewMultiSelect[string]().
				Title("Which categories?").
				Description("Space toggles, enter continues. Leave empty for any category.").
				Options(categoryOptions...).
				Value(&selectedCategories).
				Height(16).
				Filterable(true),
		),
		huh.NewGroup(
			huh.NewMultiSelect[string]().
				Title("Which difficulty?").
				Description("Leave empty for any difficulty.").
				Options(difficultyOptions...).
				Value(&selectedDifficulties),
		),
	)
	if err := runForm(cmd, u, form); err != nil {
		return err
	}

	flags := filterFlags{
		categories:   selectedCategories,
		difficulties: selectedDifficulties,
		sortKey:      string(catalog.SortByRank),
	}
	filter, err := flags.build(cat, nil)
	if err != nil {
		return err
	}
	puzzles := cat.Select(catalog.Query{Filter: filter, Sort: catalog.SortByRank, Limit: 20})
	if len(puzzles) == 0 {
		fmt.Fprintf(u.Out, "%s\n", u.StyleOut(ui.Warning, "no puzzle matches those choices"))
		return nil
	}
	fmt.Fprintf(u.Out, "%s\n\n", u.StyleOut(ui.Dim, plural(len(puzzles), "puzzle")+", easiest first"))
	printPuzzleTable(u, cat, puzzles, stars, haveProject)

	if !haveProject {
		fmt.Fprintf(u.Out, "\n%s\n", u.StyleOut(ui.Dim,
			fmt.Sprintf("advent browse new --category %s to scaffold one of these",
				strings.Join(selectedCategories, " --category "))))
		return nil
	}
	return promptScaffold(cmd, u, cat, root, cfg, puzzles)
}

// promptScaffold offers the shortlisted puzzles and scaffolds the chosen one.
func promptScaffold(cmd *cobra.Command, u *ui.UI, cat *catalog.Catalog, root string, cfg config.Config, puzzles []*catalog.Puzzle) error {
	if len(puzzles) > 12 {
		puzzles = puzzles[:12]
	}
	options := make([]huh.Option[string], 0, len(puzzles)+1)
	options = append(options, huh.NewOption("Nothing, just browsing", ""))
	for _, puzzle := range puzzles {
		options = append(options, huh.NewOption(
			fmt.Sprintf("%-9s %-38s %-8s %s", puzzle.Key(), puzzle.Title,
				catalog.FormatDuration(puzzle.Lead2), puzzle.Difficulty(len(cat.Puzzles))),
			puzzle.Key()))
	}
	var picked string
	form := newForm(huh.NewGroup(
		huh.NewSelect[string]().
			Title("Scaffold one of these?").
			Options(options...).
			Value(&picked).
			Height(15).
			Filtering(true),
	))
	if err := runForm(cmd, u, form); err != nil {
		return err
	}
	if picked == "" {
		return nil
	}
	langs, err := config.ResolveLanguages(cfg, browseNewLangs)
	if err != nil {
		return err
	}
	var chosen *catalog.Puzzle
	for _, puzzle := range puzzles {
		if puzzle.Key() == picked {
			chosen = puzzle
			break
		}
	}
	if chosen == nil {
		return errors.New("no puzzle selected")
	}
	fmt.Fprintf(u.Out, "\n%s %s\n", u.StyleOut(ui.Dim, "problem"), chosen.URL())
	return scaffoldPuzzle(cmd.Context(), root, cfg, langs, u, chosen)
}

func plural(count int, noun string) string {
	if count == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", count, noun)
}
