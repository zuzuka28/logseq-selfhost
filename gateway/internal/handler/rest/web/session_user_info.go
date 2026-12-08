package web

import (
	"context"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/gen"
	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
)

// SessionUserInfo returns the upstream-compatible account response.
func (*Handler) SessionUserInfo(
	ctx context.Context,
	_ gen.SessionUserInfoRequestObject,
) (gen.SessionUserInfoResponseObject, error) {
	current := requestFrom(ctx).Session
	if current == nil {
		return nil, modelidentity.ErrDenied
	}

	actor := current.Identity

	return gen.SessionUserInfo200JSONResponse{UserId: actor.UserID, Username: actor.Username,
		Email: actor.Email, UserGroups: []string{"rtc_2025_07_10"}}, nil
}
