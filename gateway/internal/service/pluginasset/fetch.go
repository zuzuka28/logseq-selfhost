package pluginasset

import (
	"context"
	"errors"
	"fmt"

	modelasset "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/pluginasset"
	modelsession "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/session"
)

// Fetch permits only resource downloads and revalidates the underlying session.
func (s *Service) Fetch(ctx context.Context, qry modelasset.FetchServiceQuery) (*modelasset.Asset, error) {
	sessionID, err := s.grants.Open(ctx, qry.Grant)
	if err != nil {
		return nil, fmt.Errorf("open asset grant: %w", err)
	}

	current, err := s.session.Fetch(ctx, modelsession.FetchServiceQuery{ID: sessionID})
	if err != nil {
		return nil, fmt.Errorf("authorize plugin resource: %w", err)
	}

	qryRepository := modelasset.FetchRepositoryQuery{
		UserID: current.Identity.UserID, URL: qry.URL, Version: qry.Version,
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()

	asset, err := s.files.Fetch(ctx, qryRepository)
	if err == nil {
		return asset, nil
	}

	if !errors.Is(err, modelasset.ErrNotFound) {
		return nil, fmt.Errorf("fetch cached plugin file: %w", err)
	}

	asset, err = s.repository.Fetch(ctx, qryRepository)
	if err != nil {
		return nil, fmt.Errorf("download plugin resource: %w", err)
	}

	err = s.files.Save(ctx, modelasset.SaveRepositoryCommand{Query: qryRepository, Asset: *asset})
	if err != nil {
		return nil, fmt.Errorf("persist plugin resource: %w", err)
	}

	return asset, nil
}
