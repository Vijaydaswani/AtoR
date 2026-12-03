package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"ator/internal/cli"
	"ator/internal/engine"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := cli.New().ExecuteContext(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "ator:", err)
		os.Exit(engine.Code(err))
	}
}
