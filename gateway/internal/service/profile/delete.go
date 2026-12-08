package profile

import (
	"context"
	"fmt"

	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
)

// Delete removes a user document without affecting other users or categories.
func (s *Service) Delete(ctx context.Context, cmd modelprofile.DeleteServiceCommand) error {
	if cmd.Address.Key == syncKey {
		return modelprofile.ErrInvalid
	}

	err := validateAddress(cmd.Address)
	if err != nil {
		return err
	}

	err = s.repository.Delete(ctx, modelprofile.DeleteRepositoryCommand(cmd))
	if err != nil {
		return fmt.Errorf("delete profile document: %w", err)
	}

	return nil
}
