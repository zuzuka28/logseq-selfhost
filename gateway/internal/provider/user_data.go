package provider

import (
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

func initUserData(
	directory string,
	secret []byte,
	session web.SessionService,
) (web.ProfileService, web.AssetService, error) {
	profileStore, err := repositoryprofile.NewRepository(filepath.Join(directory, "users"))
	if err != nil {
		return nil, nil, fmt.Errorf("initialize user profiles: %w", err)
	}

	files, err := pluginfile.NewRepository(filepath.Join(directory, "plugin-assets"))
	if err != nil {
		return nil, nil, fmt.Errorf("initialize plugin files: %w", err)
	}

	client := repositoryasset.NewClient(repositoryasset.NetworkOpts{Roots: nil, AllowedNetworks: nil})
	remote := repositoryasset.NewRepository(client)

	grants, err := assetgrant.NewRepository(secret)
	if err != nil {
		return nil, nil, fmt.Errorf("initialize plugin grants: %w", err)
	}

	profile := serviceprofile.NewService(profileStore)
	assets := serviceasset.NewService(remote, files, grants, session)

	return profile, assets, nil
}
