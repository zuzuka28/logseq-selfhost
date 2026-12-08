package profile

import (
	"context"
	"fmt"

	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
)

// Search lists one user's documents without returning another user's data.
func (s *Service) Search(
	ctx context.Context,
	qry modelprofile.SearchServiceQuery,
) ([]modelprofile.Document, error) {
	err := validateAddress(modelprofile.Address{UserID: qry.UserID, Category: qry.Category, Key: "all"})
	if err != nil {
		return nil, err
	}

	documents, err := s.repository.Search(ctx, modelprofile.SearchRepositoryQuery(qry))
	if err != nil {
		return nil, fmt.Errorf("search profile documents: %w", err)
	}

	visible := make([]modelprofile.Document, 0, len(documents))
	for _, document := range documents {
		if document.Key != syncKey {
			visible = append(visible, document)
		}
	}

	return visible, nil
}
