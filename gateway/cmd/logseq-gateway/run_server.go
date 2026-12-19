package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/provider"
)

func runServer(configPath string, logger *slog.Logger) (result error) {
	cfg, err := loadConfig(configPath)
	if err != nil {
		return fmt.Errorf("load gateway configuration: %w", err)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	initCtx, initCancel := context.WithTimeout(ctx, 30*time.Second)
	defer initCancel()

	runtime, err := provider.InitGateway(initCtx, *cfg, logger)
	if err != nil {
		return fmt.Errorf("initialize gateway: %w", err)
	}

	defer func() { result = errors.Join(result, runtime.Close()) }()

	return runService(ctx, runtime, logger)
}
