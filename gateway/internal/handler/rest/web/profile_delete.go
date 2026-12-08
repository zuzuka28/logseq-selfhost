package web

import (
	"context"
	"fmt"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/gen"
	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
)

// ProfileDelete removes only the authenticated user's document.
func (h *Handler) ProfileDelete(
	ctx context.Context,
	request gen.ProfileDeleteRequestObject,
) (gen.ProfileDeleteResponseObject, error) {
	current := requestFrom(ctx).Session

	err := h.profile.Delete(ctx, modelprofile.DeleteServiceCommand{Address: modelprofile.Address{
		UserID: current.Identity.UserID, Category: modelprofile.Category(request.Category), Key: request.Key,
	}})
	if err != nil {
		return nil, fmt.Errorf("delete user profile: %w", err)
	}

	return gen.ProfileDelete204Response{}, nil
}
