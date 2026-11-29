package cmd

import (
	"errors"
	"fmt"
	"io"
	"sort"
	"time"

	"github.com/spf13/cobra"

	"github.com/metruzanca/advent/internal/config"
	"github.com/metruzanca/advent/internal/day"
	"github.com/metruzanca/advent/internal/paths"
	"github.com/metruzanca/advent/internal/runner"
	"github.com/metruzanca/advent/internal/watch"
)

var (
	runLangs   []string
	runDay     int
	runYear    int
	runExample bool
	runWatch   bool
	runSave    bool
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
		if runSave && runExample {
			return errors.New("--save cannot be used with --example")
		}
		if runSave && runWatch {
			return errors.New("--save cannot be used with --watch")
		}
		r := newRunner(root, cmd.OutOrStdout(), cmd.ErrOrStderr())
		if !runWatch {
			report, runErr := r.Run(cmd.Context(), target, langs, runExample)
			if !runSave {
				return runErr
			}
			saveErr := saveResults(root, cfg, target, report, cmd.OutOrStdout(), cmd.ErrOrStderr())
			return errors.Join(runErr, saveErr)
		}

		if _, err := r.Run(cmd.Context(), target, langs, runExample); err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "advent: %v\n", err)
		}

		p := paths.New(root)
		inputPath := p.InputFile(target.Year, target.Day)
		if runExample {
			inputPath = p.ExampleFile(target.Year, target.Day)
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
		targets = append(targets, watch.Target{Path: inputPath, Lang: ""})

		return watch.Watch(cmd.Context(), targets, 300*time.Millisecond, func(changed []string) error {
			runLangs := changed
			if len(runLangs) == 0 {
				runLangs = langs
			}
			fmt.Fprintf(cmd.OutOrStdout(), "\n[%s] change detected, running %v\n", time.Now().Format("15:04:05"), runLangs)
			if _, err := r.Run(cmd.Context(), target, runLangs, runExample); err != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "advent: %v\n", err)
			}
			return nil
		})
	},
}

func saveResults(root string, cfg config.Config, target day.Target, report runner.Report, out, errOut io.Writer) error {
	langs := make([]string, 0, len(report.Results))
	for lang := range report.Results {
		langs = append(langs, lang)
	}
	sort.Strings(langs)

	saved := 0
	for _, lang := range langs {
		parts := report.Results[lang]
		part1, ok1 := parts[1]
		part2, ok2 := parts[2]
		if !ok1 || !ok2 {
			if ok1 || ok2 {
				fmt.Fprintf(errOut, "not saving %s results: both parts must succeed\n", lang)
			}
			continue
		}
		cfg.SetResult(target.Year, lang, target.Day, 1, part1)
		cfg.SetResult(target.Year, lang, target.Day, 2, part2)
		fmt.Fprintf(out, "  %-6s saved    part 1, part 2\n", lang)
		saved++
	}
	if saved == 0 {
		fmt.Fprintln(errOut, "no complete results to save")
		return nil
	}
	if err := config.Save(root, cfg); err != nil {
		return fmt.Errorf("save results: %w", err)
	}
	fmt.Fprintf(out, "saved results to %s\n", config.FileName)
	return nil
}

func init() {
	runCmd.Flags().StringSliceVar(&runLangs, "lang", nil, "language(s) to use, comma separated or repeated (default: default_language)")
	runCmd.Flags().IntVar(&runDay, "day", 0, "Advent of Code day, 1-25 (defaults to today in December)")
	runCmd.Flags().IntVar(&runYear, "year", 0, "Advent of Code year (defaults to the current year)")
	runCmd.Flags().BoolVar(&runExample, "example", false, "run the example input instead of the puzzle input")
	runCmd.Flags().BoolVarP(&runWatch, "watch", "w", false, "watch the language source folders and rerun on changes")
	runCmd.Flags().BoolVar(&runSave, "save", false, "save complete results to advent.toml")
}
