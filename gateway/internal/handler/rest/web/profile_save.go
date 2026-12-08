package web

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/gen"
	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
)

// ProfileSave binds the write to the session identity, never a request-supplied user.
func (h *Handler) ProfileSave(
	ctx context.Context,
	request gen.ProfileSaveRequestObject,
) (gen.ProfileSaveResponseObject, error) {
	if request.Body == nil {
		return nil, modelprofile.ErrInvalid
	}

	data, err := json.Marshal(request.Body)
	if err != nil {
		return nil, fmt.Errorf("encode user document: %w", err)
	}

	current := requestFrom(ctx).Session

	err = h.profile.Save(ctx, modelprofile.SaveServiceCommand{Address: modelprofile.Address{
		UserID: current.Identity.UserID, Category: modelprofile.Category(request.Category), Key: request.Key,
	}, Data: data})
	if err != nil {
		return nil, fmt.Errorf("save user profile: %w", err)
	}

	return gen.ProfileSave204Response{}, nil
}
