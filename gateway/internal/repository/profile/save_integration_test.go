package profile_test

import modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"

func (s *repositorySuite) TestSaveKeepsTheEncryptionMarkerOutsideTheChangeStream() {
	// Arrange
	repository := s.repository(s.T().TempDir())
	address := modelprofile.Address{Category: modelprofile.Preferences, Key: "__sync_key"}

	// Act
	err := repository.Save(s.T().Context(), modelprofile.SaveRepositoryCommand{
		Address: address, Data: []byte(`{"value":"internal"}`),
	})
	s.Require().NoError(err)
	stored, err := repository.Fetch(s.T().Context(), modelprofile.FetchRepositoryQuery{Address: address})
	page, pullErr := repository.Pull(s.T().Context(), modelprofile.PullRepositoryQuery{
		Cursor: 0, Limit: 100,
	})

	// Assert
	s.Require().NoError(err)
	s.Require().NoError(pullErr)
	s.JSONEq(`{"value":"internal"}`, string(stored.Data))
	s.Empty(page.Changes)
}
