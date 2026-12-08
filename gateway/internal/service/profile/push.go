package profile

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
)

// Push validates the whole batch before the repository changes any records.
func (s *Service) Push(
	ctx context.Context,
	cmd modelprofile.PushServiceCommand,
) (*modelprofile.PushResponse, error) {
	err := validatePushCommand(cmd)
	if err != nil {
		return nil, fmt.Errorf("validate profile batch: %w", err)
	}

	repositoryCommand := modelprofile.PushRepositoryCommand(cmd)

	result, err := s.repository.Push(ctx, repositoryCommand)
	if err != nil {
		return nil, fmt.Errorf("push profile changes: %w", err)
	}

	return result, nil
}

func validatePushCommand(cmd modelprofile.PushServiceCommand) error {
	if len(cmd.Operations) == 0 || len(cmd.Operations) > 100 {
		return modelprofile.ErrInvalid
	}

	for _, operation := range cmd.Operations {
		err := validatePushOperation(operation)
		if err != nil {
			return err
		}
	}

	return nil
}

func validatePushOperation(operation modelprofile.Operation) error {
	err := validateAddress(modelprofile.Address{
		Category: operation.Category, Key: operation.Key,
	})
	if err != nil {
		return err
	}

	id, err := uuid.Parse(operation.ID)
	if err != nil || id == uuid.Nil || id.String() != operation.ID {
		return modelprofile.ErrInvalid
	}

	if operation.BaseRevision < 0 || operation.Key == syncKey {
		return modelprofile.ErrInvalid
	}

	return validateOperationData(operation)
}

func validateOperationData(operation modelprofile.Operation) error {
	if operation.Deleted {
		if len(operation.Data) != 0 {
			return modelprofile.ErrInvalid
		}

		return nil
	}

	if len(operation.Data) > 1024*1024 {
		return modelprofile.ErrInvalid
	}

	var value map[string]json.RawMessage

	err := json.Unmarshal(operation.Data, &value)
	if err != nil || value == nil {
		return modelprofile.ErrInvalid
	}

	return nil
}
