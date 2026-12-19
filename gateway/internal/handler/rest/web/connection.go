package web

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	modelsession "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/session"
)

type upgradeWriter struct {
	http.ResponseWriter

	handler   *Handler
	sessionID string
	request   *http.Request
}

type trackedConnection struct {
	net.Conn

	onClose func()
	once    sync.Once
}

func (c *trackedConnection) Close() error {
	err := c.Conn.Close()
	c.once.Do(c.onClose)

	if err != nil {
		return fmt.Errorf("close sync connection: %w", err)
	}

	return nil
}

func (h *Handler) trackUpgrade(
	w http.ResponseWriter,
	r *http.Request,
	id string,
) http.ResponseWriter {
	if !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
		return w
	}

	return &upgradeWriter{ResponseWriter: w, handler: h, sessionID: id, request: r}
}

// Hijack registers an upgraded socket for logout and membership revocation.
func (w *upgradeWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	conn, buffer, err := http.NewResponseController(w.ResponseWriter).Hijack()
	if err != nil {
		return nil, nil, fmt.Errorf("hijack sync connection: %w", err)
	}

	w.handler.registerConnection(w.sessionID, conn)

	_, err = w.handler.session.Fetch(
		w.request.Context(),
		modelsession.FetchServiceQuery{ID: w.sessionID},
	)
	if err != nil {
		w.handler.CloseSessionConnections(w.sessionID)
		return nil, nil, fmt.Errorf("revalidate upgrade session: %w", err)
	}

	tracked := &trackedConnection{
		Conn: conn, onClose: func() { w.handler.removeConnection(w.sessionID, conn) }, once: sync.Once{},
	}

	return tracked, buffer, nil
}

func (h *Handler) registerConnection(id string, conn net.Conn) {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	if h.connections[id] == nil {
		h.connections[id] = make(map[net.Conn]struct{})
	}

	h.connections[id][conn] = struct{}{}
}

func (h *Handler) removeConnection(id string, conn net.Conn) {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	delete(h.connections[id], conn)

	if len(h.connections[id]) == 0 {
		delete(h.connections, id)
	}
}

// RevalidateConnections enforces session expiry and group changes on open sockets.
func (h *Handler) RevalidateConnections(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			h.CloseConnections()
			return

		case <-ticker.C:
			h.checkConnections(ctx)
		}
	}
}

func (h *Handler) checkConnections(ctx context.Context) {
	h.mutex.Lock()

	ids := make([]string, 0, len(h.connections))
	for id := range h.connections {
		ids = append(ids, id)
	}
	h.mutex.Unlock()

	for _, id := range ids {
		checkCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		_, err := h.session.Fetch(checkCtx, modelsession.FetchServiceQuery{ID: id})

		cancel()

		if err != nil {
			h.CloseSessionConnections(id)
		}
	}
}

// CloseSessionConnections closes all upgraded sockets belonging to one browser.
func (h *Handler) CloseSessionConnections(id string) {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	for conn := range h.connections[id] {
		_ = conn.Close()
	}

	delete(h.connections, id)
}

// CloseConnections closes upgraded sockets that http.Server.Shutdown does not own.
func (h *Handler) CloseConnections() {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	for id, connections := range h.connections {
		for conn := range connections {
			_ = conn.Close()
		}

		delete(h.connections, id)
	}
}
