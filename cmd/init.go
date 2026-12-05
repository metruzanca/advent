package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/metruzanca/advent/internal/config"
	"github.com/metruzanca/advent/internal/lang/registry"
	"github.com/metruzanca/advent/internal/paths"
	"github.com/metruzanca/advent/internal/toolchain"
	"github.com/metruzanca/advent/internal/ui"
)

var initCmd = &cobra.Command{
	Use:   "init <go|gleam|js|cs|python|scala>",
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
		tool := adapter.Tool()
		candidates := toolchain.Discover(cmd.Context(), tool)
		interactive := ui.IsTerminal(u.Out) && ui.IsTerminalReader(cmd.InOrStdin())
		choice, err := toolchain.Choose(
			cmd.Context(), name, tool, candidates, cfg.Command(name),
			cmd.InOrStdin(), u.Out, interactive,
		)
		if err != nil {
			return fmt.Errorf("select %s executable: %w", name, err)
		}

		result, err := adapter.Init(cmd.Context(), root, choice.Name)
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
		if len(candidates) == 0 {
			fmt.Fprintf(u.Err, "%s no %s executable found in PATH; using %s\n",
				u.StyleErr(ui.Warning, "warning:"), name, u.StyleErr(ui.Language, choice.Name))
		} else {
			fmt.Fprintf(u.Out, "%s %s\n", u.StyleOut(ui.Dim, "using"), u.StyleOut(ui.Language, choice.Label()))
		}

		added := cfg.AddLanguage(name)
		cfg.SetCommand(name, choice.Name)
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
