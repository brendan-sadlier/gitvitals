// Package main is the entrypoint for the gitvitals CLI.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"

	"github.com/brendan-sadlier/gitvitals/internal/cli"
)

// Exit codes. This file is the only place errors are mapped to codes.
const (
	exitOK        = 0
	exitFailure   = 1
	exitThreshold = 2
)

func main() {
	os.Exit(run())
}

func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	err := cli.NewRootCommand().ExecuteContext(ctx)
	return report(os.Stderr, err)
}

func report(stderr io.Writer, err error) int {
	code := exitCode(err)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "error:", err)
	}
	return code
}

func exitCode(err error) int {
	var threshold *cli.ThresholdError
	switch {
	case err == nil:
		return exitOK
	case errors.As(err, &threshold):
		return exitThreshold
	default:
		return exitFailure
	}
}
