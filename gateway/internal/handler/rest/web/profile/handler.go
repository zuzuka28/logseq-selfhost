// Package profile handles the plugin profile synchronization protocol.
package profile

// Handler maps profile synchronization requests to service operations.
type Handler struct {
	profile Service
}

// NewHandler assembles the profile controller.
func NewHandler(service Service) *Handler {
	return &Handler{profile: service}
}
