// Package pluginasset handles capability-scoped plugin resources.
package pluginasset

import "log/slog"

// Handler maps plugin resource requests to the asset service.
type Handler struct {
	asset  Service
	logger *slog.Logger
}

// NewHandler assembles the plugin asset controller.
func NewHandler(service Service, logger *slog.Logger) *Handler {
	return &Handler{asset: service, logger: logger}
}
