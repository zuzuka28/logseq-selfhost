package web

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/gen"
	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
)

// ProfileSearch lists this user's installed plugins, preferences, settings or files.
func (h *Handler) ProfileSearch(
	ctx context.Context,
	request gen.ProfileSearchRequestObject,
) (gen.ProfileSearchResponseObject, error) {
	current := requestFrom(ctx).Session

	documents, err := h.profile.Search(ctx, modelprofile.SearchServiceQuery{
		UserID: current.Identity.UserID, Category: modelprofile.Category(request.Category),
	})
	if err != nil {
		return nil, fmt.Errorf("search user profile: %w", err)
	}

	values := make(gen.ProfileSearch200JSONResponse, len(documents))
	for _, document := range documents {
		var value map[string]any

		err = json.Unmarshal(document.Data, &value)
		if err != nil {
			return nil, fmt.Errorf("decode profile item: %w", err)
		}

		values[document.Key] = value
	}

	return values, nil
}
