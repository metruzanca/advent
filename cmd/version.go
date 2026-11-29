package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/metruzanca/advent/internal/ui"
	"github.com/metruzanca/advent/internal/version"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		u := commandUI(cmd)
		lines := strings.Split(strings.TrimRight(version.Full(), "\n"), "\n")
		for i, line := range lines {
			if i == 0 {
				fmt.Fprintln(u.Out, u.StyleOut(ui.Bold, line))
				continue
			}
			fmt.Fprintln(u.Out, u.StyleOut(ui.Dim, line))
		}
		return nil
	},
}
