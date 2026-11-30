package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/metruzanca/advent/internal/config"
)

var (
	newLangs []string
	newDay   int
	newYear  int
)

var newCmd = &cobra.Command{
	Use:   "new",
	Short: "Create the current day's solution files and input",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		root, cfg, err := loadProject()
		if err != nil {
			return err
		}
		target, err := resolveTarget(newYear, newDay)
		if err != nil {
			return err
		}
		langs, err := config.ResolveLanguages(cfg, newLangs)
		if err != nil {
			return err
		}
		u := commandUI(cmd)
		r := newRunner(root, cfg, u)
		if err := r.Scaffold(cmd.Context(), target, langs); err != nil {
			return fmt.Errorf("scaffold %s: %w", target, err)
		}
		return nil
	},
}

func init() {
	newCmd.Flags().StringSliceVar(&newLangs, "lang", nil, "language(s) to use, comma separated or repeated (default: default_language)")
	newCmd.Flags().IntVar(&newDay, "day", 0, "Advent of Code day, 1-25 (defaults to today in December, UTC-5/EST)")
	newCmd.Flags().IntVar(&newYear, "year", 0, "Advent of Code year (defaults to the current year, UTC-5/EST)")
}
