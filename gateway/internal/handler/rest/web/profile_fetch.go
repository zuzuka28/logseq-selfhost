package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/gen"
	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
)

// ProfileFetch returns only data owned by the authenticated user.
func (h *Handler) ProfileFetch(
	ctx context.Context,
	request gen.ProfileFetchRequestObject,
) (gen.ProfileFetchResponseObject, error) {
	current := requestFrom(ctx).Session

	result, err := h.profile.Fetch(ctx, modelprofile.FetchServiceQuery{Address: modelprofile.Address{
		UserID: current.Identity.UserID, Category: modelprofile.Category(request.Category), Key: request.Key,
	}})
	if errors.Is(err, modelprofile.ErrNotFound) {
		return gen.ProfileFetch404Response{}, nil
	}

	if err != nil {
		return nil, fmt.Errorf("fetch user profile: %w", err)
	}

	var value gen.ProfileDocument

	err = json.Unmarshal(result.Data, &value)
	if err != nil {
		return nil, fmt.Errorf("decode profile response: %w", err)
	}

	return gen.ProfileFetch200JSONResponse(value), nil
}
