// Package main is the entrypoint for the gitvitals CLI.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/brendan-sadlier/gitvitals/internal/cli"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if err := cli.NewRootCommand().ExecuteContext(ctx); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "error:", err)
		stop()
		os.Exit(1) //nolint:gocritic // we want to exit with a non-zero code on error
	}
}
