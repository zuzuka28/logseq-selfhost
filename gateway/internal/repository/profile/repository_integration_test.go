package profile_test

import (
	"testing"

	"github.com/stretchr/testify/suite"
	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
	repositoryprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/repository/profile"
)

const owner = "00000000-0000-4000-8000-000000000001"

type repositorySuite struct{ suite.Suite }

func TestProfileRepository(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(repositorySuite))
}

func (s *repositorySuite) repository(directory string) *repositoryprofile.Repository {
	s.T().Helper()

	repository, err := repositoryprofile.NewRepository(s.T().Context(), directory, owner)
	s.Require().NoError(err)

	s.T().Cleanup(func() { s.NoError(repository.Close()) })

	return repository
}

func operation(id string) modelprofile.Operation {
	return modelprofile.Operation{
		ID: id, Category: modelprofile.Settings, Key: "fixture", BaseRevision: 0,
		Data: []byte(`{"answer":42}`), Deleted: false,
	}
}
