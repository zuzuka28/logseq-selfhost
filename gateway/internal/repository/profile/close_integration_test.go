package profile_test

import modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"

func (s *repositorySuite) TestClosePreventsRequestsFromReopeningTheDatabase() {
	// Arrange
	repository := s.repository(s.T().TempDir())
	s.Require().NoError(repository.Close())
	// Act
	_, err := repository.Pull(s.T().Context(), modelprofile.PullRepositoryQuery{Cursor: 0, Limit: 100})
	// Assert
	s.Require().ErrorContains(err, "database is closed")
}
