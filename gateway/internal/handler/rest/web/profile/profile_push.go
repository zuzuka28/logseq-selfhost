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

// ProfilePush binds all operations to the authenticated session identity.
func (h *Handler) ProfilePush(
	ctx context.Context,
	request gen.ProfilePushRequestObject,
) (gen.ProfilePushResponseObject, error) {
	command, err := prepareProfilePushCommand(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("prepare profile batch: %w", err)
	}

	result, err := h.profile.Push(ctx, command)
	if err != nil {
		return nil, fmt.Errorf("push profile: %w", err)
	}

	return prepareProfilePushResponse(result)
}

func prepareProfilePushCommand(
	ctx context.Context,
	request gen.ProfilePushRequestObject,
) (modelprofile.PushServiceCommand, error) {
	command := modelprofile.PushServiceCommand{Operations: nil}

	current := httprequest.From(ctx).Session
	if current == nil {
		return command, modelidentity.ErrDenied
	}

	if request.Body == nil {
		return command, modelprofile.ErrInvalid
	}

	operations, err := mapProfileOperations(request.Body.Operations)
	if err != nil {
		return command, err
	}

	return modelprofile.PushServiceCommand{Operations: operations}, nil
}

func mapProfileOperations(items []gen.ProfileOperation) ([]modelprofile.Operation, error) {
	operations := make([]modelprofile.Operation, 0, len(items))
	for _, item := range items {
		operation, err := mapProfileOperation(item)
		if err != nil {
			return nil, err
		}

		operations = append(operations, operation)
	}

	return operations, nil
}

func mapProfileOperation(item gen.ProfileOperation) (modelprofile.Operation, error) {
	operation := modelprofile.Operation{
		ID: item.Id.String(), Category: modelprofile.Category(item.Category), Key: item.Key,
		BaseRevision: item.BaseRevision, Data: nil, Deleted: item.Deleted,
	}
	if item.Data == nil {
		return operation, nil
	}

	data, err := json.Marshal(item.Data)
	if err != nil {
		return operation, fmt.Errorf("encode profile mutation: %w", err)
	}

	operation.Data = data

	return operation, nil
}

func prepareProfilePushResponse(result *modelprofile.PushResponse) (gen.ProfilePush200JSONResponse, error) {
	response := gen.ProfilePush200JSONResponse{Results: make([]gen.ProfileResult, 0, len(result.Results))}
	for _, item := range result.Results {
		change, err := mapProfileChange(item.Change)
		if err != nil {
			return response, err
		}

		response.Results = append(response.Results, gen.ProfileResult{
			Id: item.ID, Conflict: item.Conflict, Change: change,
		})
	}

	return response, nil
}
