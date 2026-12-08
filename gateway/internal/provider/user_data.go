package provider

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/repository/assetgrant"
	repositoryasset "github.com/zuzuka28/logseq-selfhost/gateway/internal/repository/pluginasset"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/repository/pluginfile"
	repositoryprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/repository/profile"
	serviceasset "github.com/zuzuka28/logseq-selfhost/gateway/internal/service/pluginasset"
	serviceprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/service/profile"
)

type userData struct {
	profile *serviceprofile.Service
	assets  *serviceasset.Service
	store   *repositoryprofile.Repository
}

func initUserData(
	ctx context.Context,
	directory, owner string,
	secret []byte,
	session web.SessionService,
) (*userData, error) {
	files, err := pluginfile.NewRepository(filepath.Join(directory, "plugin-assets"))
	if err != nil {
		return nil, fmt.Errorf("initialize plugin files: %w", err)
	}

	client := repositoryasset.NewClient(repositoryasset.NetworkOpts{Roots: nil, AllowedNetworks: nil})
	remote := repositoryasset.NewRepository(client)

	grants, err := assetgrant.NewRepository(secret)
	if err != nil {
		return nil, fmt.Errorf("initialize plugin grants: %w", err)
	}

	store, err := repositoryprofile.NewRepository(ctx, directory, owner)
	if err != nil {
		return nil, fmt.Errorf("initialize tenant profile: %w", err)
	}

	return &userData{
		profile: serviceprofile.NewService(store),
		assets:  serviceasset.NewService(remote, files, grants, session),
		store:   store,
	}, nil
}
