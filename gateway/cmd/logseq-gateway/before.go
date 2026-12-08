package main

import (
	"fmt"
	"os"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/config"
	"go.yaml.in/yaml/v3"
)

func loadConfig(path string) (*config.Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open configuration: %w", err)
	}
	defer func() { _ = file.Close() }()

	var cfg config.Config

	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)

	err = decoder.Decode(&cfg)
	if err != nil {
		return nil, fmt.Errorf("decode configuration: %w", err)
	}

	if secret := os.Getenv("OIDC_CLIENT_SECRET"); secret != "" {
		cfg.OIDC.ClientSecret = secret
	}

	if secret := os.Getenv("SESSION_SECRET"); secret != "" {
		cfg.SessionSecret = secret
	}

	err = cfg.Validate()
	if err != nil {
		return nil, fmt.Errorf("validate configuration: %w", err)
	}

	return &cfg, nil
}
