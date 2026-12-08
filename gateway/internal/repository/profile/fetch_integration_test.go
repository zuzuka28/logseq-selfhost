package profile_test

import modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"

func (s *repositorySuite) TestFetchDoesNotExposeAnotherTenantsDocument() {
	// Arrange
	repository := s.repository(s.T().TempDir())
	address := modelprofile.Address{Category: modelprofile.Preferences, Key: "__sync_key"}
	err := repository.Save(s.T().Context(), modelprofile.SaveRepositoryCommand{
		Address: address, Data: []byte(`{"value":"private"}`),
	})
	s.Require().NoError(err)

	otherTenant := s.repository(s.T().TempDir())

	// Act
	_, err = otherTenant.Fetch(s.T().Context(), modelprofile.FetchRepositoryQuery{Address: address})

	// Assert
	s.Require().ErrorIs(err, modelprofile.ErrNotFound)
}
