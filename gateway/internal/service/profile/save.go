package profile

import (
	"context"
	"encoding/json"
	"fmt"

	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
)

// Save persists a JSON object; browser caches are not authoritative.
func (s *Service) Save(ctx context.Context, cmd modelprofile.SaveServiceCommand) error {
	if cmd.Address.Key == syncKey {
		return modelprofile.ErrInvalid
	}

	err := validateAddress(cmd.Address)
	if err != nil {
		return err
	}

	if len(cmd.Data) > 1024*1024 || !json.Valid(cmd.Data) || len(cmd.Data) == 0 || cmd.Data[0] != '{' {
		return fmt.Errorf("profile content: %w", modelprofile.ErrInvalid)
	}

	err = s.repository.Save(ctx, modelprofile.SaveRepositoryCommand(cmd))
	if err != nil {
		return fmt.Errorf("save profile document: %w", err)
	}

	return nil
}
