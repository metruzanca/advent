package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/metruzanca/advent/internal/config"
	"github.com/metruzanca/advent/internal/lang/registry"
	"github.com/metruzanca/advent/internal/paths"
)

var initCmd = &cobra.Command{
	Use:   "init <go|gleam|js>",
	Short: "Initialize a language in this Advent of Code project",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := config.NormalizeLanguage(args[0])
		if err := config.ValidateLanguage(name); err != nil {
			return err
		}
		cwd, err := os.Getwd()
		if err != nil {
			return err
		}
		root, ok := config.FindRoot(cwd)
		if !ok {
			root = cwd
		}
		cfg, err := config.Load(root)
		if err != nil {
			if !os.IsNotExist(err) {
				return err
			}
			cfg = config.New()
		}
		adapter := registry.All()[name]
		result, err := adapter.Init(cmd.Context(), root)
		p := paths.New(root)
		for _, path := range result.Created {
			if p.IsSupport(path) {
				continue
			}
			fmt.Fprintf(cmd.OutOrStdout(), "created %s\n", rel(root, path))
		}
		if err != nil {
			return err
		}
		added := cfg.AddLanguage(name)
		if err := config.Save(root, cfg); err != nil {
			return err
		}
		if added {
			fmt.Fprintf(cmd.OutOrStdout(), "initialized %s in %s\n", name, root)
			if cfg.DefaultLanguage == name {
				fmt.Fprintln(cmd.OutOrStdout(), "default_language is now", name)
			}
		} else {
			fmt.Fprintf(cmd.OutOrStdout(), "%s is already initialized in %s\n", name, root)
		}
		return nil
	},
}

func rel(root, path string) string {
	r, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return r
}
