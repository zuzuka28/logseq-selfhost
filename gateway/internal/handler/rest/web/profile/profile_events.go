package profile

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/gen"
	httprequest "github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/request"
	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
)

type profileEventsResponse struct {
	service Service
	request *http.Request
}

// ProfileEvents opens a session-tracked notification stream. Hints contain no documents.
func (h *Handler) ProfileEvents(
	ctx context.Context,
	_ gen.ProfileEventsRequestObject,
) (gen.ProfileEventsResponseObject, error) {
	metadata := httprequest.From(ctx)
	if metadata.Session == nil {
		return nil, modelidentity.ErrDenied
	}

	return profileEventsResponse{
		service: h.profile, request: metadata.Request,
	}, nil
}

// VisitProfileEventsResponse upgrades, registers and runs the notification stream.
func (response profileEventsResponse) VisitProfileEventsResponse(w http.ResponseWriter) error {
	connection, err := websocket.Accept(w, response.request, nil)
	if err != nil {
		// Accept has already written the handshake failure to the HTTP response.
		return nil
	}
	defer func() { _ = connection.CloseNow() }()

	ctx := connection.CloseRead(response.request.Context())
	response.streamChanges(ctx, connection)

	return nil
}

func (response profileEventsResponse) streamChanges(ctx context.Context, connection *websocket.Conn) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	cursor := 0
	for {
		next, err := response.sendChanges(ctx, connection, cursor)
		if err != nil {
			return
		}

		cursor = next

		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
		}
	}
}

func (response profileEventsResponse) sendChanges(
	ctx context.Context,
	connection *websocket.Conn,
	cursor int,
) (int, error) {
	result, err := response.service.Pull(ctx, modelprofile.PullServiceQuery{
		Cursor: cursor, Limit: nil,
	})
	if err != nil {
		return cursor, fmt.Errorf("poll profile changes: %w", err)
	}

	if result.Cursor == cursor {
		return cursor, nil
	}

	writeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	err = wsjson.Write(writeCtx, connection, map[string]any{"type": "changed", "cursor": result.Cursor})
	if err != nil {
		return cursor, fmt.Errorf("write profile hint: %w", err)
	}

	return result.Cursor, nil
}
