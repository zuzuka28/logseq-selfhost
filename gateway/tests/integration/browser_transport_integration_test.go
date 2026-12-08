//go:build browser_integration

package integration_test

import (
	"net/http"
	"strings"
	"sync"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web"
)

// browserTransport makes profile transport failures deterministic per device.
// This control endpoint exists only in the disposable browser test server.
type browserTransport struct {
	handler     *web.Handler
	mutex       sync.RWMutex
	unavailable map[string]bool
}

func (transport *browserTransport) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if transport.changeAvailability(w, r) {
		return
	}

	if strings.HasPrefix(r.URL.Path, "/selfhost/profile-sync/") && transport.isUnavailable(r) {
		http.Error(w, "Profile transport is offline", http.StatusServiceUnavailable)
		return
	}

	transport.handler.ServeHTTP(w, r)
}

func (transport *browserTransport) changeAvailability(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodPost || r.URL.Path != "/__test/profile-network" {
		return false
	}

	cookie, err := r.Cookie("__Host-logseq")
	if err != nil {
		http.Error(w, "Test session required", http.StatusBadRequest)
		return true
	}

	offline := r.URL.Query().Get("offline") == "true"

	transport.mutex.Lock()
	transport.unavailable[cookie.Value] = offline
	transport.mutex.Unlock()

	if offline {
		transport.handler.CloseSessionConnections(cookie.Value)
	}

	w.WriteHeader(http.StatusNoContent)

	return true
}

func (transport *browserTransport) isUnavailable(r *http.Request) bool {
	cookie, err := r.Cookie("__Host-logseq")
	if err != nil {
		return false
	}

	transport.mutex.RLock()
	defer transport.mutex.RUnlock()

	return transport.unavailable[cookie.Value]
}
