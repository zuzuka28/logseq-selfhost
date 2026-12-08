package profile

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/gen"
	httprequest "github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/request"
	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
)

// ProfilePull returns only the current user's immutable change stream.
func (h *Handler) ProfilePull(
	ctx context.Context,
	request gen.ProfilePullRequestObject,
) (gen.ProfilePullResponseObject, error) {
	query, err := prepareProfilePullQuery(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("prepare profile cursor: %w", err)
	}

	result, err := h.profile.Pull(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("pull profile: %w", err)
	}

	return prepareProfilePullResponse(result)
}

func prepareProfilePullQuery(
	ctx context.Context,
	request gen.ProfilePullRequestObject,
) (modelprofile.PullServiceQuery, error) {
	current := httprequest.From(ctx).Session
	if current == nil {
		return modelprofile.PullServiceQuery{Cursor: 0, Limit: nil}, modelidentity.ErrDenied
	}

	cursor := 0
	if request.Params.Cursor != nil {
		cursor = *request.Params.Cursor
	}

	return modelprofile.PullServiceQuery{
		Cursor: cursor, Limit: request.Params.Limit,
	}, nil
}

func prepareProfilePullResponse(result *modelprofile.PullResponse) (gen.ProfilePull200JSONResponse, error) {
	response := gen.ProfilePull200JSONResponse{
		Changes: make([]gen.ProfileChange, 0, len(result.Changes)), Cursor: result.Cursor, More: result.More,
	}
	for _, item := range result.Changes {
		change, err := mapProfileChange(item)
		if err != nil {
			return response, err
		}

		response.Changes = append(response.Changes, change)
	}

	return response, nil
}

func mapProfileChange(change modelprofile.Change) (gen.ProfileChange, error) {
	result := gen.ProfileChange{
		Category: string(change.Category), Key: change.Key, Revision: change.Revision,
		Deleted: change.Deleted, Data: nil,
	}
	if change.Deleted {
		return result, nil
	}

	var document gen.ProfileDocument

	err := json.Unmarshal(change.Data, &document)
	if err != nil {
		return result, fmt.Errorf("decode profile change: %w", err)
	}

	result.Data = &document

	return result, nil
}
