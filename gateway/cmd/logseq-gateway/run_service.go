package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/provider"
)

func runService(ctx context.Context, runtime *provider.Runtime, logger *slog.Logger) error {
	workerCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	workerDone := make(chan struct{})
	go func() { defer close(workerDone); runtime.Handler.RevalidateConnections(workerCtx) }()

	serverDone := make(chan error, 1)
	go func() { serverDone <- runtime.Server.ListenAndServe() }()

	logger.InfoContext(ctx, "gateway listening")

	var serverErr error
	select {
	case <-ctx.Done():
	case serverErr = <-serverDone:
	}

	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
	defer shutdownCancel()

	shutdownErr := runtime.Server.Shutdown(shutdownCtx)

	<-workerDone

	if serverErr != nil && !errors.Is(serverErr, http.ErrServerClosed) {
		return fmt.Errorf("serve gateway: %w", serverErr)
	}

	if shutdownErr != nil {
		return fmt.Errorf("shutdown gateway: %w", shutdownErr)
	}

	return nil
}
