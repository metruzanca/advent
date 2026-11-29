package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/metruzanca/advent/cmd"
	"github.com/metruzanca/advent/internal/ui"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := cmd.Execute(ctx); err != nil {
		u := ui.New(os.Stdout, os.Stderr, cmd.ActiveColorMode())
		fmt.Fprintf(os.Stderr, "%s %v\n", u.StyleErr(ui.Error, "advent:"), err)
		os.Exit(1)
	}
}
