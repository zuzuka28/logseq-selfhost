package web

import "net/http"

// ServeHTTP runs the configured middleware and ordered routing table.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.http.ServeHTTP(w, r)
}
