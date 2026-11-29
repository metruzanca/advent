package cmd

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/metruzanca/advent/internal/aoc"
	"github.com/metruzanca/advent/internal/config"
	"github.com/metruzanca/advent/internal/day"
	"github.com/metruzanca/advent/internal/lang/registry"
	"github.com/metruzanca/advent/internal/runner"
	"github.com/metruzanca/advent/internal/version"
)

var rootCmd = &cobra.Command{
	Use:           "advent",
	Short:         "Generate and run Advent of Code solutions in Go, Gleam, and JavaScript",
	SilenceUsage:  true,
	SilenceErrors: true,
	Version:       version.Display(),
}

func Execute(ctx context.Context) error {
	return rootCmd.ExecuteContext(ctx)
}

func init() {
	rootCmd.SetVersionTemplate("advent {{.Version}}\n")
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(newCmd)
	rootCmd.AddCommand(runCmd)
	rootCmd.AddCommand(versionCmd)
}

func projectRoot() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	root, ok := config.FindRoot(cwd)
	if !ok {
		return "", fmt.Errorf("advent.toml not found; run `advent init <go|gleam|js>` first")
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

func newRunner(root string, out, errOut io.Writer) *runner.Runner {
	var client *aoc.Client
	if session := os.Getenv("AOC_SESSION"); session != "" {
		client = aoc.New(session)
	}
	return runner.New(root, registry.All(), client, out, errOut)
}

func resolveTarget(yearFlag, dayFlag int) (day.Target, error) {
	target, err := day.Resolve(time.Now(), yearFlag, dayFlag)
	if err != nil {
		return day.Target{}, err
	}
	if target.Year > time.Now().Year()+1 {
		return day.Target{}, fmt.Errorf("year %d is too far in the future", target.Year)
	}
	return target, nil
}
