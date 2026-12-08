// Command logseq-gateway runs one Authentik-protected Logseq tenant.
package main

import (
	"flag"
	"log/slog"
	"os"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	configPath := flag.String(
		"config",
		"./config/config.yaml",
		"Path to gateway YAML configuration",
	)

	flag.Parse()

	err := runServer(*configPath, logger)
	if err != nil {
		logger.Error("gateway stopped", slog.String("error", err.Error()))
		os.Exit(1)
	}
}
