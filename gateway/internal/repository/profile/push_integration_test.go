package profile_test

import (
	"sync"

	"github.com/google/uuid"
	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
	repositoryprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/repository/profile"
)

func (s *repositorySuite) TestPushRollsBackAChangedReplayInsideTheBatch() {
	// Arrange
	repository := s.repository(s.T().TempDir())
	first := operation(uuid.NewString())
	changed := first
	changed.Data = []byte(`{"answer":99}`)

	// Act
	_, err := repository.Push(s.T().Context(), modelprofile.PushRepositoryCommand{
		Operations: []modelprofile.Operation{first, changed},
	})
	page, pullErr := repository.Pull(s.T().Context(), modelprofile.PullRepositoryQuery{
		Cursor: 0, Limit: 100,
	})

	// Assert
	s.Require().ErrorIs(err, modelprofile.ErrInvalid)
	s.Require().NoError(pullErr)
	s.Empty(page.Changes)
}

func (s *repositorySuite) TestPushSerializesIndependentConnections() {
	// Arrange
	directory := s.T().TempDir()
	first := s.repository(directory)
	second := s.repository(directory)
	_, err := first.Pull(s.T().Context(), modelprofile.PullRepositoryQuery{
		Cursor: 0, Limit: 100,
	})
	s.Require().NoError(err)

	var waiting sync.WaitGroup

	results := make(chan *modelprofile.PushResponse, 2)
	failures := make(chan error, 2)

	// Act
	for _, repository := range []*repositoryprofile.Repository{first, second} {
		waiting.Go(func() {
			result, pushErr := repository.Push(s.T().Context(), modelprofile.PushRepositoryCommand{
				Operations: []modelprofile.Operation{operation(uuid.NewString())},
			})
			results <- result

			failures <- pushErr
		})
	}

	waiting.Wait()
	close(results)
	close(failures)

	// Assert
	for pushErr := range failures {
		s.Require().NoError(pushErr)
	}

	conflicts := 0

	for result := range results {
		if result.Results[0].Conflict {
			conflicts++
		}
	}

	s.Equal(1, conflicts)
}
