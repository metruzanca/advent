package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/metruzanca/advent/internal/config"
	"github.com/metruzanca/advent/internal/lang/registry"
	"github.com/metruzanca/advent/internal/paths"
	"github.com/metruzanca/advent/internal/ui"
)

var initCmd = &cobra.Command{
	Use:   "init <go|gleam|js|cs>",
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
		u := commandUI(cmd)
		adapter := registry.All()[name]
		result, err := adapter.Init(cmd.Context(), root)
		p := paths.New(root)
		for _, path := range result.Created {
			if p.IsSupport(path) {
				continue
			}
			fmt.Fprintf(u.Out, "%s %s\n", u.StyleOut(ui.Success, "created"), rel(root, path))
		}
		if err != nil {
			return err
		}
		added := cfg.AddLanguage(name)
		if err := config.Save(root, cfg); err != nil {
			return err
		}
		if added {
			fmt.Fprintf(u.Out, "%s %s in %s\n", u.StyleOut(ui.Success, "initialized"), u.StyleOut(ui.Language, name), root)
			if cfg.DefaultLanguage == name {
				fmt.Fprintf(u.Out, "%s %s\n", u.StyleOut(ui.Dim, "default_language is now"), u.StyleOut(ui.Language, name))
			}
		} else {
			fmt.Fprintf(u.Out, "%s %s in %s\n", u.StyleOut(ui.Language, name), u.StyleOut(ui.Warning, "is already initialized"), root)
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
