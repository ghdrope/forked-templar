package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"
)

func main() {
	os.Exit(run())
}

// run is main without os.Exit, so the deferred calls (signal handler, log
// flush) always run before the process exits.
func run() int {
	// Setup a context that is automatically cancelled on SIGINT/SIGTERM.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger, err := zap.NewProduction()
	if err != nil {
		panic(err)
	}
	defer func() {
		_ = logger.Sync()
	}()

	zap.ReplaceGlobals(logger)

	if err := Execute(ctx); err != nil {
		zap.L().Error("fatal error during execution", zap.Error(err))
		return 1
	}
	return 0
}
