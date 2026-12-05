package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/metruzanca/advent/internal/aoc"
	"github.com/metruzanca/advent/internal/config"
	"github.com/metruzanca/advent/internal/day"
	"github.com/metruzanca/advent/internal/lang/registry"
	"github.com/metruzanca/advent/internal/runner"
	"github.com/metruzanca/advent/internal/ui"
	"github.com/metruzanca/advent/internal/version"
)

var (
	rootCmd         *cobra.Command
	colorFlag       string
	activeColorMode = ui.Auto
)

func init() {
	rootCmd = &cobra.Command{
		Use:           "advent",
		Short:         "Generate and run Advent of Code solutions in Go, Gleam, JavaScript, C#, Python, and Scala",
		SilenceUsage:  true,
		SilenceErrors: true,
		Version:       version.Display(),
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			mode, err := ui.ParseMode(colorFlag)
			if err != nil {
				return err
			}
			activeColorMode = mode
			return nil
		},
	}
	rootCmd.SetVersionTemplate("advent {{.Version}}\n")
	rootCmd.PersistentFlags().StringVar(&colorFlag, "color", "auto", "color output: auto, always, never")
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(newCmd)
	rootCmd.AddCommand(runCmd)
	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(browseCmd)
}

func Execute(ctx context.Context) error {
	return rootCmd.ExecuteContext(ctx)
}

func ActiveColorMode() ui.Mode {
	return activeColorMode
}

func commandUI(cmd *cobra.Command) *ui.UI {
	mode, err := ui.ParseMode(colorFlag)
	if err != nil {
		mode = ui.Auto
	}
	return ui.New(cmd.OutOrStdout(), cmd.ErrOrStderr(), mode)
}

func projectRoot() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	root, ok := config.FindRoot(cwd)
	if !ok {
		return "", fmt.Errorf("advent.toml not found; run `advent init <go|gleam|js|cs|python|scala>` first")
	}
	return root, nil
}

func loadProject() (string, config.Config, error) {
	root, err := projectRoot()
	if err != nil {
		return "", config.Config{}, err
	}
	cfg, err := config.Load(root)
	if err != nil {
		return "", config.Config{}, err
	}
	return root, cfg, nil
}

func newRunner(root string, cfg config.Config, u *ui.UI) *runner.Runner {
	var client *aoc.Client
	if session := os.Getenv("AOC_SESSION"); session != "" {
		client = aoc.New(session)
	}
	commands := make(map[string]string, len(cfg.Languages))
	for _, name := range cfg.Languages {
		commands[name] = cfg.Command(name)
	}
	return runner.New(root, registry.All(), commands, client, u)
}

func resolveTarget(yearFlag, dayFlag int) (day.Target, error) {
	now := day.Now()
	target, err := day.Resolve(now, yearFlag, dayFlag)
	if err != nil {
		return day.Target{}, err
	}
	if target.Year > now.Year()+1 {
		return day.Target{}, fmt.Errorf("year %d is too far in the future", target.Year)
	}
	return target, nil
}
