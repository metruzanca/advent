package cmd

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/metruzanca/advent/internal/config"
	"github.com/metruzanca/advent/internal/paths"
	"github.com/metruzanca/advent/internal/watch"
)

var (
	runLangs   []string
	runDay     int
	runYear    int
	runExample bool
	runWatch   bool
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
		r := newRunner(root, cmd.OutOrStdout(), cmd.ErrOrStderr())
		if !runWatch {
			return r.Run(cmd.Context(), target, langs, runExample)
		}

		if err := r.Run(cmd.Context(), target, langs, runExample); err != nil {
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
			if err := r.Run(cmd.Context(), target, runLangs, runExample); err != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "advent: %v\n", err)
			}
			return nil
		})
	},
}

func init() {
	runCmd.Flags().StringSliceVar(&runLangs, "lang", nil, "limit to initialized language(s), comma separated or repeated")
	runCmd.Flags().IntVar(&runDay, "day", 0, "Advent of Code day, 1-25 (defaults to today in December)")
	runCmd.Flags().IntVar(&runYear, "year", 0, "Advent of Code year (defaults to the current year)")
	runCmd.Flags().BoolVar(&runExample, "example", false, "run the example input instead of the puzzle input")
	runCmd.Flags().BoolVarP(&runWatch, "watch", "w", false, "watch the language source folders and rerun on changes")
}
