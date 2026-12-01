package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/metruzanca/advent/internal/catalog"
	"github.com/metruzanca/advent/internal/config"
	"github.com/metruzanca/advent/internal/day"
	"github.com/metruzanca/advent/internal/ui"
)

// filterFlags holds the shared puzzle-selection flags. The zero value matches
// everything, so commands only override the defaults they care about.
type filterFlags struct {
	categories   []string
	years        []string
	days         []int
	difficulties []string
	minLead      time.Duration
	maxLead      time.Duration
	minTrail     time.Duration
	maxTrail     time.Duration
	text         string
	solved       bool
	unsolved     bool
	sortKey      string
	reverse      bool
	limit        int
	random       bool
}

var (
	browseListFlags    = filterFlags{sortKey: string(catalog.SortByYear), limit: 25}
	browseNewFlags     = filterFlags{sortKey: string(catalog.SortByRank), limit: 10}
	browseSimilarFlags = filterFlags{sortKey: string(catalog.SortByRank), limit: 5}

	browseNewLangs []string
	browseNewDry   bool

	browseSimilarSolved bool
	browseSimilarNew    bool
)

var browseCmd = &cobra.Command{
	Use:   "browse",
	Short: "Browse and search past Advent of Code puzzles",
	Long: `Browse the 262 past puzzles (2015-2025) shipped with advent.

Every puzzle carries the categories it belongs to, how long the first ten
solvers needed for each part, and how long the 2500th part two star took.
Use it to find practice problems by topic or difficulty, or to find
something similar to a day you already solved.

Timings are averages from topaz/aoc-tmp-stats and are not human
averages. Categories come from u/Boojum's "524 Stars" guide.`,
	Example: `  advent browse --category bfs --max-lead 10m
  advent browse --sort comments --limit 20 --reverse
  advent browse show 2019/14
  advent browse similar 2021/15
  advent browse similar --solved
  advent browse new --category grids --random
  advent browse categories
  advent browse years`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, _ []string) error {
		return runBrowseList(cmd)
	},
}

var browseShowCmd = &cobra.Command{
	Use:   "show <year> <day>",
	Short: "Show one puzzle's categories, timings, and links",
	Example: `  advent browse show 2019 14
  advent browse show 2019/14`,
	Args: cobra.RangeArgs(1, 2),
	RunE: func(cmd *cobra.Command, args []string) error {
		year, day, err := parsePuzzleArgs(args)
		if err != nil {
			return err
		}
		cat, err := catalog.Load()
		if err != nil {
			return err
		}
		puzzle, ok := cat.Lookup(year, day)
		if !ok {
			return notInCatalog(year, day)
		}
		_, cfg, haveProject, err := loadProjectOptional()
		if err != nil {
			return err
		}
		stars := 0
		if haveProject {
			stars = savedStars(cfg, year, day)
		}
		renderPuzzle(commandUI(cmd), cat, puzzle, stars, haveProject)
		return nil
	},
}

var browseNewCmd = &cobra.Command{
	Use:   "new",
	Short: "Create solution files for a past puzzle you pick",
	Long: `Pick a past puzzle with the same filters as "advent browse" and scaffold it
into this project, downloading its input when AOC_SESSION is set.

The puzzle lands in the usual places (inputs/<year>/<day>.txt,
go/aoc<year>/day<day>, and so on), so "advent run --year <year> --day <day>"
works as normal.`,
	Example: `  advent browse new --category grids --max-lead 5m --random
  advent browse new --year 2019 --day 14
  advent browse new --difficulty easy --unsolved --random`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, _ []string) error {
		root, cfg, ok, err := loadProjectOptional()
		if err != nil {
			return err
		}
		if !ok {
			return errors.New("advent browse new must run inside a project; create one with `advent init go`")
		}
		langs, err := config.ResolveLanguages(cfg, browseNewLangs)
		if err != nil {
			return err
		}
		cat, err := catalog.Load()
		if err != nil {
			return err
		}
		filter, err := browseNewFlags.build(cat, solvedSet(cfg))
		if err != nil {
			return err
		}
		q, err := browseNewFlags.query(filter)
		if err != nil {
			return err
		}
		u := commandUI(cmd)
		puzzle, err := choosePuzzle(cmd, u, cat, q)
		if err != nil {
			return err
		}
		fmt.Fprintf(u.Out, "%s %s\n", u.StyleOut(ui.Dim, "problem"), puzzle.URL())
		if browseNewDry {
			fmt.Fprintf(u.Out, "%s\n", u.StyleOut(ui.Dim, "dry run: no files written"))
			return nil
		}
		return scaffoldPuzzle(cmd.Context(), root, cfg, langs, u, puzzle)
	},
}

func init() {
	addFilterFlags(browseCmd, &browseListFlags, true)
	browseCmd.AddCommand(browseShowCmd, browseNewCmd, browseSimilarCmd, browseCategoriesCmd, browseYearsCmd)

	addFilterFlags(browseNewCmd, &browseNewFlags, true)
	browseNewCmd.Flags().StringSliceVar(&browseNewLangs, "lang", nil, "language(s) to use, comma separated or repeated (default: default_language)")
	browseNewCmd.Flags().BoolVar(&browseNewDry, "dry-run", false, "print the chosen puzzle without writing files")

	addFilterFlags(browseSimilarCmd, &browseSimilarFlags, false)
	browseSimilarCmd.Flags().BoolVar(&browseSimilarSolved, "solved", false, "use every locally solved puzzle as a seed")
	browseSimilarCmd.Flags().BoolVar(&browseSimilarNew, "new", false, "scaffold the best match")
	browseSimilarCmd.Flags().StringSliceVar(&browseNewLangs, "lang", nil, "language(s) to use with --new")
}

func addFilterFlags(cmd *cobra.Command, f *filterFlags, withStatus bool) {
	cmd.Flags().StringSliceVarP(&f.categories, "category", "c", nil, "category slug, name, or alias; repeatable, and every one must match")
	cmd.Flags().StringSliceVarP(&f.years, "year", "y", nil, "event year or range, e.g. 2019 or 2018-2022")
	cmd.Flags().IntSliceVar(&f.days, "day", nil, "day of December (repeatable)")
	cmd.Flags().StringSliceVarP(&f.difficulties, "difficulty", "d", nil, "difficulty bucket: easy, medium, hard, brutal")
	cmd.Flags().DurationVar(&f.minLead, "min-lead", 0, "minimum first-ten part two time, e.g. 10m")
	cmd.Flags().DurationVar(&f.maxLead, "max-lead", 0, "maximum first-ten part two time, e.g. 10m")
	cmd.Flags().DurationVar(&f.minTrail, "min-trail", 0, "minimum 2500th-star part two time")
	cmd.Flags().DurationVar(&f.maxTrail, "max-trail", 0, "maximum 2500th-star part two time")
	cmd.Flags().StringVarP(&f.text, "text", "t", "", "match part of the title")
	if withStatus {
		cmd.Flags().BoolVar(&f.solved, "solved", false, "only puzzles solved in this project")
		cmd.Flags().BoolVar(&f.unsolved, "unsolved", false, "skip puzzles solved in this project")
	}
	cmd.Flags().StringVarP(&f.sortKey, "sort", "s", f.sortKey, "sort by: year, rank, lead, trail, comments, desc, loc")
	cmd.Flags().BoolVarP(&f.reverse, "reverse", "r", false, "reverse the sort order")
	cmd.Flags().IntVarP(&f.limit, "limit", "n", f.limit, "maximum puzzles (0 for all)")
	cmd.Flags().BoolVar(&f.random, "random", false, "shuffle instead of sorting")
}

// build turns the flags into a catalog filter.
func (f *filterFlags) build(c *catalog.Catalog, solved map[string]bool) (catalog.Filter, error) {
	var filter catalog.Filter
	for _, name := range f.categories {
		category, ok := c.Category(name)
		if !ok {
			return filter, fmt.Errorf("unknown category %q; run `advent browse categories` to list them", name)
		}
		filter.Categories = append(filter.Categories, category)
	}
	years, err := expandYears(f.years)
	if err != nil {
		return filter, err
	}
	for _, year := range years {
		if !containsYear(c.Years, year) {
			return filter, fmt.Errorf("no puzzles for %d; the catalog covers %d-%d",
				year, c.Years[0], c.Years[len(c.Years)-1])
		}
	}
	filter.Years = years
	for _, day := range f.days {
		if day < 1 || day > 25 {
			return filter, fmt.Errorf("day must be between 1 and 25, got %d", day)
		}
	}
	filter.Days = f.days
	for _, name := range f.difficulties {
		bucket := strings.ToLower(strings.TrimSpace(name))
		if !containsFold(catalog.Difficulties, bucket) {
			return filter, fmt.Errorf("unknown difficulty %q; expected easy, medium, hard, or brutal", name)
		}
		filter.Difficulties = append(filter.Difficulties, bucket)
	}
	if f.minLead > 0 && f.maxLead > 0 && f.minLead > f.maxLead {
		return filter, errors.New("--min-lead is greater than --max-lead")
	}
	if f.minTrail > 0 && f.maxTrail > 0 && f.minTrail > f.maxTrail {
		return filter, errors.New("--min-trail is greater than --max-trail")
	}
	filter.MinLead = f.minLead
	filter.MaxLead = f.maxLead
	filter.MinTrail = f.minTrail
	filter.MaxTrail = f.maxTrail
	filter.Text = f.text
	switch {
	case f.solved && f.unsolved:
		return filter, errors.New("--solved and --unsolved cannot be combined")
	case f.solved || f.unsolved:
		if solved == nil {
			return filter, errors.New("--solved and --unsolved need an advent.toml; run from a project made with `advent init`")
		}
		filter.Solved = solved
		if f.solved {
			filter.Status = catalog.StatusSolved
		} else {
			filter.Status = catalog.StatusUnsolved
		}
	}
	return filter, nil
}

func (f *filterFlags) query(filter catalog.Filter) (catalog.Query, error) {
	sortKey, ok := catalog.ParseSortKey(f.sortKey)
	if !ok {
		return catalog.Query{}, fmt.Errorf("unknown sort %q; expected one of %s",
			f.sortKey, strings.Join(catalog.SortKeys, ", "))
	}
	return catalog.Query{
		Filter:  filter,
		Sort:    sortKey,
		Reverse: f.reverse,
		Random:  f.random,
	}, nil
}

// expandYears accepts "2019", "2018-2022", and any mix of them.
func expandYears(values []string) ([]int, error) {
	var years []int
	seen := make(map[int]bool)
	add := func(year int) error {
		if year < 2015 || year > 2100 {
			return fmt.Errorf("year %d is out of range", year)
		}
		if !seen[year] {
			seen[year] = true
			years = append(years, year)
		}
		return nil
	}
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		from, to, isRange := strings.Cut(value, "-")
		if !isRange {
			year, err := strconv.Atoi(value)
			if err != nil {
				return nil, fmt.Errorf("bad year %q", value)
			}
			if err := add(year); err != nil {
				return nil, err
			}
			continue
		}
		start, err := strconv.Atoi(strings.TrimSpace(from))
		if err != nil {
			return nil, fmt.Errorf("bad year range %q", value)
		}
		end, err := strconv.Atoi(strings.TrimSpace(to))
		if err != nil {
			return nil, fmt.Errorf("bad year range %q", value)
		}
		if start > end {
			start, end = end, start
		}
		for year := start; year <= end; year++ {
			if err := add(year); err != nil {
				return nil, err
			}
		}
	}
	sort.Ints(years)
	return years, nil
}

func containsYear(years []int, want int) bool {
	for _, year := range years {
		if year == want {
			return true
		}
	}
	return false
}

func containsFold(values []string, want string) bool {
	for _, value := range values {
		if strings.EqualFold(value, want) {
			return true
		}
	}
	return false
}

// loadProjectOptional finds the project, returning ok=false outside one.
func loadProjectOptional() (string, config.Config, bool, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", config.Config{}, false, err
	}
	root, found := config.FindRoot(cwd)
	if !found {
		return "", config.Config{}, false, nil
	}
	cfg, err := config.Load(root)
	if err != nil {
		return "", config.Config{}, false, err
	}
	return root, cfg, true, nil
}

// solvedSet keys solved puzzles by "year/day". A puzzle counts as solved when
// either part has a saved answer.
func solvedSet(cfg config.Config) map[string]bool {
	solved := make(map[string]bool)
	for year, days := range cfg.Results {
		for day, result := range days {
			if result.Part1 != "" || result.Part2 != "" {
				solved[year+"/"+day] = true
			}
		}
	}
	return solved
}

// starCounts records how many parts have saved answers per "year/day".
func starCounts(cfg config.Config) map[string]int {
	stars := make(map[string]int)
	for year, days := range cfg.Results {
		for day, result := range days {
			count := 0
			if result.Part1 != "" {
				count++
			}
			if result.Part2 != "" {
				count++
			}
			if count > 0 {
				stars[year+"/"+day] = count
			}
		}
	}
	return stars
}

func savedStars(cfg config.Config, year, day int) int {
	stars := 0
	if answer, ok := cfg.Result(year, day, 1); ok && answer != "" {
		stars++
	}
	if answer, ok := cfg.Result(year, day, 2); ok && answer != "" {
		stars++
	}
	return stars
}

func parsePuzzleArgs(args []string) (int, int, error) {
	switch len(args) {
	case 1:
		year, day, ok := strings.Cut(args[0], "/")
		if !ok {
			return 0, 0, fmt.Errorf("expected <year>/<day> or <year> <day>, got %q", args[0])
		}
		y, err := strconv.Atoi(strings.TrimSpace(year))
		if err != nil {
			return 0, 0, fmt.Errorf("bad year %q", year)
		}
		d, err := strconv.Atoi(strings.TrimSpace(day))
		if err != nil {
			return 0, 0, fmt.Errorf("bad day %q", day)
		}
		return y, d, nil
	case 2:
		y, err := strconv.Atoi(strings.TrimSpace(args[0]))
		if err != nil {
			return 0, 0, fmt.Errorf("bad year %q", args[0])
		}
		d, err := strconv.Atoi(strings.TrimSpace(args[1]))
		if err != nil {
			return 0, 0, fmt.Errorf("bad day %q", args[1])
		}
		return y, d, nil
	default:
		return 0, 0, errors.New("expected <year>/<day> or <year> <day>")
	}
}

func notInCatalog(year, dayOfMonth int) error {
	current := day.Now().Year()
	if year >= current {
		return fmt.Errorf("%d/%d is not in the catalog yet; the current season is added by the next annual update (catalog covers 2015-%d)",
			year, dayOfMonth, current-1)
	}
	return fmt.Errorf("%d/%d is not in the catalog (day must be 1-25 and year 2015 or later)", year, dayOfMonth)
}

func runBrowseList(cmd *cobra.Command) error {
	u := commandUI(cmd)
	cat, err := catalog.Load()
	if err != nil {
		return err
	}
	root, cfg, haveProject, err := loadProjectOptional()
	if err != nil {
		return err
	}
	var solved map[string]bool
	var stars map[string]int
	if haveProject {
		solved = solvedSet(cfg)
		stars = starCounts(cfg)
	}
	interactive := ui.IsTerminal(u.Out) && ui.IsTerminalReader(cmd.InOrStdin())
	if interactive && !browseListFlags.customized(cmd) {
		return browseInteractive(cmd, u, cat, root, cfg, haveProject, stars)
	}
	filter, err := browseListFlags.build(cat, solved)
	if err != nil {
		return err
	}
	q, err := browseListFlags.query(filter)
	if err != nil {
		return err
	}
	puzzles := cat.Select(q)
	if browseListFlags.limit > 0 && len(puzzles) > browseListFlags.limit {
		fmt.Fprintf(u.Out, "%s\n", u.StyleOut(ui.Dim, fmt.Sprintf(
			"%s match, showing %d", plural(len(puzzles), "puzzle"), browseListFlags.limit)))
		puzzles = puzzles[:browseListFlags.limit]
	} else {
		fmt.Fprintf(u.Out, "%s\n", u.StyleOut(ui.Dim, plural(len(puzzles), "puzzle")+" match"))
	}
	if len(puzzles) == 0 {
		return nil
	}
	printPuzzleTable(u, cat, puzzles, stars, haveProject)
	fmt.Fprintf(u.Out, "\n%s\n", u.StyleOut(ui.Dim,
		"advent browse show <year>/<day> for details, or advent browse similar <year>/<day> for lookalikes"))
	return nil
}

// customized reports whether any filter flag was set explicitly.
func (f *filterFlags) customized(cmd *cobra.Command) bool {
	custom := false
	cmd.Flags().Visit(func(flag *pflag.Flag) {
		// --color is inherited from the root command and says nothing about
		// which puzzles the user wants.
		if flag.Name == "color" {
			return
		}
		custom = true
	})
	return custom
}

func printPuzzleTable(u *ui.UI, cat *catalog.Catalog, puzzles []*catalog.Puzzle, stars map[string]int, showStars bool) {
	t := &table{
		headers:   []string{"YEAR", "DAY", "TITLE", "LEAD", "TRAIL", "DIFFICULTY", "TAGS"},
		maxWidths: []int{0, 0, 42, 0, 0, 0, 46},
	}
	for _, puzzle := range puzzles {
		tags := make([]string, 0, len(puzzle.Categories))
		for _, category := range puzzle.Categories {
			tags = append(tags, category.Slug)
		}
		bucket := puzzle.Difficulty(len(cat.Puzzles))
		row := []cell{
			plain(strconv.Itoa(puzzle.Year)),
			plain(fmt.Sprintf("%02d", puzzle.Day)),
			plain(puzzle.Title),
			plain(catalog.FormatDuration(puzzle.Lead2)),
			plain(catalog.FormatDuration(puzzle.Trail2)),
			styled(bucket, difficultyStyle(bucket)),
			plain(strings.Join(tags, ", ")),
		}
		if showStars {
			row = append(row, styled(starsGlyph(stars[puzzle.Key()]), ui.Success))
		}
		t.add(row...)
	}
	if showStars {
		t.headers = append(t.headers, "STARS")
		t.maxWidths = append(t.maxWidths, 0)
	}
	t.render(u, u.Out)
}

func starsGlyph(stars int) string {
	switch {
	case stars >= 2:
		return "**"
	case stars == 1:
		return "*"
	default:
		return ""
	}
}

func difficultyStyle(bucket string) ui.Style {
	switch bucket {
	case catalog.DifficultyEasy:
		return ui.Success
	case catalog.DifficultyHard:
		return ui.Warning
	case catalog.DifficultyBrutal:
		return ui.Error
	default:
		return ui.Plain
	}
}

func renderPuzzle(u *ui.UI, cat *catalog.Catalog, puzzle *catalog.Puzzle, stars int, haveProject bool) {
	total := len(cat.Puzzles)
	fmt.Fprintf(u.Out, "%s %s\n", u.StyleOut(ui.Header, puzzle.Key()), u.StyleOut(ui.Bold, puzzle.Title))
	row := func(label, value string) {
		fmt.Fprintf(u.Out, "  %s %s\n", u.StyleOut(ui.Dim, fmt.Sprintf("%-10s", label)), value)
	}
	difficulty := puzzle.Difficulty(total)
	row("difficulty", u.StyleOut(difficultyStyle(difficulty), difficulty)+
		fmt.Sprintf("  (#%d of %d by first-ten part two time)", puzzle.Rank, total))
	row("lead", fmt.Sprintf("%s part one, %s part two, averaged over the first ten solvers",
		catalog.FormatDuration(puzzle.Lead1), catalog.FormatDuration(puzzle.Lead2)))
	row("trail", fmt.Sprintf("%s for the 2500th part two star", catalog.FormatDuration(puzzle.Trail2)))
	row("size", fmt.Sprintf("%d + %d characters, %s lines of code",
		puzzle.DescPart1, puzzle.DescPart2, linesOfCode(puzzle)))
	row("comments", fmt.Sprintf("%d in the megathread", puzzle.Comments))
	for i, category := range puzzle.Categories {
		label := ""
		if i == 0 {
			label = "categories"
		}
		row(label, fmt.Sprintf("%s  (#%d of %d)", category.Name,
			categoryRank(cat, category, puzzle), cat.Count(category)))
	}
	row("problem", puzzle.URL())
	row("megathread", puzzle.ThreadURL)
	if haveProject {
		progress := "no parts saved locally"
		switch stars {
		case 1:
			progress = "part one saved locally"
		case 2:
			progress = "both parts saved locally"
		}
		row("progress", progress)
	}
	fmt.Fprintf(u.Out, "\n%s\n", u.StyleOut(ui.Dim,
		fmt.Sprintf("advent browse similar %s for puzzles like this one", puzzle.Key())))
}

func linesOfCode(puzzle *catalog.Puzzle) string {
	switch {
	case puzzle.LOCPart1 == 0 && puzzle.LOCPart2 == 0:
		return "unknown"
	case puzzle.LOCPart2 == 0:
		return fmt.Sprintf("%d", puzzle.LOCPart1)
	default:
		return fmt.Sprintf("%d + %d", puzzle.LOCPart1, puzzle.LOCPart2)
	}
}

// categoryRank is the puzzle's position in its category, ordered by lead time
// the same way the source guide lists them.
func categoryRank(cat *catalog.Catalog, category *catalog.Category, puzzle *catalog.Puzzle) int {
	for i, member := range cat.Members(category) {
		if member == puzzle {
			return i + 1
		}
	}
	return 0
}

// choosePuzzle picks one puzzle from a query, prompting when several match and
// the terminal allows it.
func choosePuzzle(cmd *cobra.Command, u *ui.UI, cat *catalog.Catalog, q catalog.Query) (*catalog.Puzzle, error) {
	puzzles := cat.Select(q)
	switch len(puzzles) {
	case 0:
		return nil, errors.New("no puzzle matches those filters; widen them or run `advent browse categories`")
	case 1:
		return puzzles[0], nil
	}
	if q.Random {
		return puzzles[0], nil
	}
	interactive := ui.IsTerminal(u.Out) && ui.IsTerminalReader(cmd.InOrStdin())
	if !interactive {
		return nil, fmt.Errorf("%d puzzles match; add --random, narrow the filters, or run in a terminal to pick one", len(puzzles))
	}
	shortlist := puzzles
	if len(shortlist) > 12 {
		shortlist = shortlist[:12]
	}
	return promptPuzzle(cmd, u, cat, shortlist)
}

func promptPuzzle(cmd *cobra.Command, u *ui.UI, cat *catalog.Catalog, puzzles []*catalog.Puzzle) (*catalog.Puzzle, error) {
	options := make([]huh.Option[string], 0, len(puzzles))
	for _, puzzle := range puzzles {
		options = append(options, huh.NewOption(
			fmt.Sprintf("%-9s %-38s %-8s %s", puzzle.Key(), puzzle.Title,
				catalog.FormatDuration(puzzle.Lead2), puzzle.Difficulty(len(cat.Puzzles))),
			puzzle.Key()))
	}
	var picked string
	form := newForm(huh.NewGroup(
		huh.NewSelect[string]().
			Title("Which puzzle?").
			Options(options...).
			Value(&picked).
			Height(15).
			Filtering(true),
	))
	if err := runForm(cmd, u, form); err != nil {
		return nil, err
	}
	for _, puzzle := range puzzles {
		if puzzle.Key() == picked {
			return puzzle, nil
		}
	}
	return nil, errors.New("no puzzle selected")
}

func newForm(groups ...*huh.Group) *huh.Form {
	return huh.NewForm(groups...).WithTheme(huh.ThemeCharm())
}

func runForm(cmd *cobra.Command, u *ui.UI, form *huh.Form) error {
	return form.
		WithInput(cmd.InOrStdin()).
		WithOutput(u.Out).
		WithAccessible(os.Getenv("ACCESSIBLE") != "").
		RunWithContext(cmd.Context())
}

func scaffoldPuzzle(ctx context.Context, root string, cfg config.Config, langs []string, u *ui.UI, puzzle *catalog.Puzzle) error {
	target := day.Target{Year: puzzle.Year, Day: puzzle.Day}
	r := newRunner(root, cfg, u)
	return r.Scaffold(ctx, target, langs)
}
