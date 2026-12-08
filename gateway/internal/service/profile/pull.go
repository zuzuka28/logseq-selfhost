package profile

import (
	"context"
	"fmt"

	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
)

// Pull lists only this owner's revisions, retaining tombstones and stable ordering.
func (s *Service) Pull(
	ctx context.Context,
	qry modelprofile.PullServiceQuery,
) (*modelprofile.PullResponse, error) {
	err := validatePullQuery(qry)
	if err != nil {
		return nil, fmt.Errorf("validate profile cursor: %w", err)
	}

	repositoryQuery := preparePullRepositoryQuery(qry)

	result, err := s.repository.Pull(ctx, repositoryQuery)
	if err != nil {
		return nil, fmt.Errorf("pull profile changes: %w", err)
	}

	return result, nil
}

func validatePullQuery(qry modelprofile.PullServiceQuery) error {
	if qry.Cursor < 0 || (qry.Limit != nil && (*qry.Limit < 1 || *qry.Limit > 500)) {
		return modelprofile.ErrInvalid
	}

	return nil
}

func preparePullRepositoryQuery(qry modelprofile.PullServiceQuery) modelprofile.PullRepositoryQuery {
	limit := 100
	if qry.Limit != nil {
		limit = *qry.Limit
	}

	return modelprofile.PullRepositoryQuery{Cursor: qry.Cursor, Limit: limit}
}
