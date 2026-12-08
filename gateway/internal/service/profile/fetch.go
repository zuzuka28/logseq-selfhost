package profile

import (
	"context"
	"fmt"

	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
)

// Fetch reads one document using the caller's verified user UUID.
func (s *Service) Fetch(
	ctx context.Context,
	qry modelprofile.FetchServiceQuery,
) (*modelprofile.Document, error) {
	if qry.Address.Key == syncKey {
		return nil, modelprofile.ErrInvalid
	}

	err := validateAddress(qry.Address)
	if err != nil {
		return nil, err
	}

	document, err := s.repository.Fetch(ctx, modelprofile.FetchRepositoryQuery(qry))
	if err != nil {
		return nil, fmt.Errorf("fetch profile document: %w", err)
	}

	return document, nil
}
