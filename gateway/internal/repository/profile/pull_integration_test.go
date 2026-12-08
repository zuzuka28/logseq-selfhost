package profile_test

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"

	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
)

func legacyDigest(value string) string {
	hash := sha256.Sum256([]byte(value))
	return hex.EncodeToString(hash[:])
}

func (s *repositorySuite) TestPullImportsLegacyDataOnceAndKeepsInternalKeysPrivate() {
	// Arrange
	directory := s.T().TempDir()
	category := filepath.Join(directory, "users", legacyDigest(owner), legacyDigest("preferences"))
	s.Require().NoError(os.MkdirAll(category, 0o700))
	path := filepath.Join(category, "old.json")
	s.Require().NoError(os.WriteFile(path, []byte(`{"key":"YWxs","data":{"theme":"dark"}}`), 0o600))

	marker := filepath.Join(category, "marker.json")
	s.Require().NoError(os.WriteFile(marker,
		[]byte(`{"key":"__sync_key","data":{"value":"private"}}`), 0o600))
	repository := s.repository(directory)
	query := modelprofile.PullRepositoryQuery{Cursor: 0, Limit: 100}

	// Act
	page, err := repository.Pull(s.T().Context(), query)
	s.Require().NoError(err)
	s.Require().NoError(os.WriteFile(path, []byte(`{"key":"YWxs","data":{"theme":"stale"}}`), 0o600))
	reopened := s.repository(directory)
	again, err := reopened.Pull(s.T().Context(), query)

	// Assert
	s.Require().NoError(err)
	s.Require().Len(page.Changes, 1)
	s.Equal("YWxs", page.Changes[0].Key)
	s.JSONEq(`{"theme":"dark"}`, string(page.Changes[0].Data))
	s.Equal(page, again)
}
