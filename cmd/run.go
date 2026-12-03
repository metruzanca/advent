package cmd

import (
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/metruzanca/advent/internal/config"
	"github.com/metruzanca/advent/internal/day"
	"github.com/metruzanca/advent/internal/paths"
	"github.com/metruzanca/advent/internal/runner"
	"github.com/metruzanca/advent/internal/ui"
	"github.com/metruzanca/advent/internal/watch"
)

var (
	runLangs   []string
	runDay     int
	runYear    int
	runExample bool
	runWatch   bool
	runSave    bool
	runTime    bool
)

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Run a day's solution",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		root, cfg, err := loadProject()
		if err != nil {
			return err
		}
		target, err := resolveTarget(runYear, runDay)
		if err != nil {
			return err
		}
		langs, err := config.ResolveLanguages(cfg, runLangs)
		if err != nil {
			return err
		}
		if runSave && runWatch {
			return errors.New("--save cannot be used with --watch")
		}
		u := commandUI(cmd)
		r := newRunner(root, cfg, u)
		r.ShowTiming = runTime
		if !runExample {
			r.Expected = savedExpectations(cfg, target, langs)
			if runTime {
				r.ExpectedTiming = savedTimingExpectations(cfg, target, langs)
			}
		}
		if !runWatch {
			report, runErr := r.Run(cmd.Context(), target, langs, runExample)
			if !runSave {
				return runErr
			}
			var saveErr error
			if runExample {
				saveErr = saveExampleResults(root, target, report, u)
			} else {
				saveErr = saveResults(root, cfg, target, report, u, runTime)
			}
			return errors.Join(runErr, saveErr)
		}

		if _, err := r.Run(cmd.Context(), target, langs, runExample); err != nil {
			fmt.Fprintf(u.Err, "%s %v\n", u.StyleErr(ui.Error, "advent:"), err)
		}

		p := paths.New(root)
		inputPaths := []string{p.InputFile(target.Year, target.Day)}
		if runExample {
			inputPaths = []string{p.ExamplesFile(target.Year, target.Day)}
		}
		var targets []watch.Target
		for _, name := range langs {
			adapter := r.Adapters[name]
			if adapter == nil {
				continue
			}
			for _, path := range adapter.WatchTargets(root, target.Year, target.Day) {
				targets = append(targets, watch.Target{Path: path, Lang: name})
			}
		}
		for _, path := range inputPaths {
			targets = append(targets, watch.Target{Path: path, Lang: ""})
		}
		if runExample {
			// Watch the inputs directory so creating or removing examples.toml
			// is picked up even when neither example file existed at startup.
			targets = append(targets, watch.Target{Path: p.YearInputsDir(target.Year), Lang: ""})
		}

		return watch.Watch(cmd.Context(), targets, 300*time.Millisecond, func(changed []string) error {
			runLangs := changed
			if len(runLangs) == 0 {
				runLangs = langs
			}
			fmt.Fprintf(u.Out, "\n%s %s %s\n",
				u.StyleOut(ui.Dim, "["+time.Now().Format("15:04:05")+"]"),
				u.StyleOut(ui.Warning, "change detected, running"),
				u.StyleOut(ui.Language, strings.Join(runLangs, ", ")),
			)
			if _, err := r.Run(cmd.Context(), target, runLangs, runExample); err != nil {
				fmt.Fprintf(u.Err, "%s %v\n", u.StyleErr(ui.Error, "advent:"), err)
			}
			return nil
		})
	},
}

func savedExpectations(cfg config.Config, target day.Target, langs []string) map[string]map[int]string {
	return sharedExpectations(langs, func(part int) (string, bool) {
		return cfg.Result(target.Year, target.Day, part)
	})
}

// sharedExpectations builds the same per-part expectation for every language,
// because saved answers are no longer keyed by language.
func sharedExpectations(langs []string, lookup func(part int) (string, bool)) map[string]map[int]string {
	parts := make(map[int]string)
	for _, part := range []int{1, 2} {
		if value, ok := lookup(part); ok {
			parts[part] = value
		}
	}
	if len(parts) == 0 {
		return nil
	}
	out := make(map[string]map[int]string, len(langs))
	for _, lang := range langs {
		copied := make(map[int]string, len(parts))
		for part, value := range parts {
			copied[part] = value
		}
		out[lang] = copied
	}
	return out
}

func savedTimingExpectations(cfg config.Config, target day.Target, langs []string) map[string]runner.TimingExpectation {
	out := make(map[string]runner.TimingExpectation)
	for _, lang := range langs {
		expectation := runner.TimingExpectation{Parts: make(map[int]time.Duration)}
		if value, ok := cfg.ParseTiming(target.Year, lang, target.Day); ok {
			expectation.Parse = value
			expectation.HasParse = true
		}
		if value, ok := cfg.Timing(target.Year, lang, target.Day, 1); ok {
			expectation.Parts[1] = value
		}
		if value, ok := cfg.Timing(target.Year, lang, target.Day, 2); ok {
			expectation.Parts[2] = value
		}
		if expectation.HasParse || len(expectation.Parts) > 0 {
			out[lang] = expectation
		}
	}
	return out
}

func saveResults(root string, cfg config.Config, target day.Target, report runner.Report, u *ui.UI, saveTiming bool) error {
	langs := make([]string, 0, len(report.Results)+len(report.Todos))
	seen := make(map[string]bool)
	for lang := range report.Results {
		seen[lang] = true
		langs = append(langs, lang)
	}
	for lang := range report.Todos {
		if !seen[lang] {
			langs = append(langs, lang)
		}
	}
	sort.Strings(langs)

	savedParts := 0
	todoSeen := false
	for _, lang := range langs {
		parts := report.Results[lang]
		partTimings := report.Timings[lang]
		todos := report.Todos[lang]
		var saved []string
		savedTiming := false
		for _, part := range []int{1, 2} {
			answer, ok := parts[part]
			if !ok {
				continue
			}
			cfg.SetResult(target.Year, target.Day, part, answer)
			saved = append(saved, fmt.Sprintf("part %d", part))
			if saveTiming {
				if timing, ok := partTimings[part]; ok && timing != nil && timing.Solve > 0 {
					cfg.SetTiming(target.Year, lang, target.Day, part, timing.Solve)
					savedTiming = true
				}
			}
		}
		if saveTiming && len(saved) > 0 {
			parseTiming, hasParse := time.Duration(0), false
			for _, part := range []int{1, 2} {
				if _, ok := parts[part]; !ok {
					continue
				}
				if timing, ok := partTimings[part]; ok && timing != nil && timing.HasParse {
					parseTiming = timing.Parse
					hasParse = true
					break
				}
			}
			if hasParse {
				cfg.SetParseTiming(target.Year, lang, target.Day, parseTiming)
				savedTiming = true
			} else {
				cfg.SetParseTiming(target.Year, lang, target.Day, 0)
			}
		}
		if len(saved) > 0 {
			suffix := ""
			if savedTiming {
				suffix = " + timings"
			}
			fmt.Fprintf(u.Out, "  %s %s %s%s\n",
				u.StyleOut(ui.Language, fmt.Sprintf("%-6s", lang)),
				u.StyleOut(ui.Success, fmt.Sprintf("%-8s", "saved")),
				strings.Join(saved, ", "),
				suffix,
			)
			savedParts += len(saved)
		}
		if len(todos) > 0 {
			todoSeen = true
			fmt.Fprintf(u.Out, "  %s %s %s (not saved)\n",
				u.StyleOut(ui.Language, fmt.Sprintf("%-6s", lang)),
				u.StyleOut(ui.Warning, fmt.Sprintf("%-8s", "todo")),
				formatParts(todos),
			)
		}
	}
	if savedParts == 0 {
		if todoSeen {
			fmt.Fprintln(u.Out, u.StyleOut(ui.Dim, "nothing to save yet"))
			return nil
		}
		fmt.Fprintln(u.Err, u.StyleErr(ui.Warning, "no results to save"))
		return nil
	}
	if err := config.Save(root, cfg); err != nil {
		return fmt.Errorf("save results: %w", err)
	}
	fmt.Fprintf(u.Out, "%s %s\n", u.StyleOut(ui.Success, "saved results to"), config.FileName)
	return nil
}

// formatParts renders a sorted part list such as "part 1, part 2".
func formatParts(parts map[int]bool) string {
	names := make([]string, 0, len(parts))
	for _, part := range []int{1, 2} {
		if parts[part] {
			names = append(names, fmt.Sprintf("part %d", part))
		}
	}
	return strings.Join(names, ", ")
}

func saveExampleResults(root string, target day.Target, report runner.Report, u *ui.UI) error {
	saved := make(map[string][]string)
	todos := make(map[string][]string)
	answers := make(map[int]map[int]string)
	for _, example := range report.Examples {
		langs := make([]string, 0, len(example.Results)+len(example.Todos))
		seen := make(map[string]bool)
		for lang := range example.Results {
			seen[lang] = true
			langs = append(langs, lang)
		}
		for lang := range example.Todos {
			if !seen[lang] {
				langs = append(langs, lang)
			}
		}
		sort.Strings(langs)
		for _, lang := range langs {
			if example.Todos[lang][example.Part] {
				todos[lang] = append(todos[lang], example.Label)
				continue
			}
			answer, ok := example.Results[lang][example.Part]
			if !ok {
				continue
			}
			if answers[example.Part] == nil {
				answers[example.Part] = make(map[int]string)
			}
			answers[example.Part][example.Index] = answer
			saved[lang] = append(saved[lang], example.Label)
		}
	}

	langs := make([]string, 0, len(saved)+len(todos))
	seen := make(map[string]bool)
	for lang := range saved {
		seen[lang] = true
		langs = append(langs, lang)
	}
	for lang := range todos {
		if !seen[lang] {
			langs = append(langs, lang)
		}
	}
	sort.Strings(langs)
	savedParts := 0
	todoSeen := false
	for _, lang := range langs {
		if len(saved[lang]) > 0 {
			fmt.Fprintf(u.Out, "  %s %s %s\n",
				u.StyleOut(ui.Language, fmt.Sprintf("%-6s", lang)),
				u.StyleOut(ui.Success, fmt.Sprintf("%-8s", "saved")),
				strings.Join(saved[lang], ", "),
			)
			savedParts += len(saved[lang])
		}
		if len(todos[lang]) > 0 {
			todoSeen = true
			fmt.Fprintf(u.Out, "  %s %s %s (not saved)\n",
				u.StyleOut(ui.Language, fmt.Sprintf("%-6s", lang)),
				u.StyleOut(ui.Warning, fmt.Sprintf("%-8s", "todo")),
				strings.Join(todos[lang], ", "),
			)
		}
	}
	if savedParts == 0 {
		if todoSeen {
			fmt.Fprintln(u.Out, u.StyleOut(ui.Dim, "nothing to save yet"))
			return nil
		}
		fmt.Fprintln(u.Err, u.StyleErr(ui.Warning, "no results to save"))
		return nil
	}
	path := paths.New(root).ExamplesFile(target.Year, target.Day)
	if err := runner.UpdateExampleAnswers(path, answers); err != nil {
		return fmt.Errorf("save example answers: %w", err)
	}
	name := path
	if rel, err := filepath.Rel(root, path); err == nil {
		name = rel
	}
	fmt.Fprintf(u.Out, "%s %s\n", u.StyleOut(ui.Success, "saved example answers to"), name)
	return nil
}

func init() {
	runCmd.Flags().StringSliceVar(&runLangs, "lang", nil, "language(s) to use, comma separated or repeated (default: default_language)")
	runCmd.Flags().IntVar(&runDay, "day", 0, "Advent of Code day, 1-25 (defaults to today in December, UTC-5/EST)")
	runCmd.Flags().IntVar(&runYear, "year", 0, "Advent of Code year (defaults to the current year, UTC-5/EST)")
	runCmd.Flags().BoolVar(&runExample, "example", false, "run the example input instead of the puzzle input")
	runCmd.Flags().BoolVarP(&runWatch, "watch", "w", false, "watch the language source folders and rerun on changes")
	runCmd.Flags().BoolVar(&runSave, "save", false, "save successful part results to advent.toml (example answers to examples.toml, timings with --time)")
	runCmd.Flags().BoolVar(&runTime, "time", false, "show parse and part timings averaged over 5 runs with the slowest dropped")
}
