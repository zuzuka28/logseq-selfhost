package integration_test

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	coreoidc "github.com/coreos/go-oidc/v3/oidc"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/gen"
	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/repository/bridge"
)

func (s *gatewaySuite) TestSessionFetchKeepsEncryptionMarkerAcrossLoginsAndRestart() {
	// Arrange
	p := s.provider(alice)
	g := s.gateway(p, "personal", modelidentity.Policy{UserID: alice})
	cookie := s.login(g, p)
	first := s.request(g, http.MethodGet, "/selfhost/session", cookie, "")

	var before gen.Tokens
	s.Require().NoError(json.NewDecoder(first.Body).Decode(&before))

	// Act
	logout := s.request(g, http.MethodPost, "/selfhost/logout", cookie, g.origin)
	cookie = s.login(g, p)
	second := s.request(g, http.MethodGet, "/selfhost/session", cookie, "")

	var after gen.Tokens
	s.Require().NoError(json.NewDecoder(second.Body).Decode(&after))

	reopened, err := bridge.NewRepository(g.directory, "personal", g.origin+"/selfhost/", time.Now)

	// Assert
	s.Require().NoError(err)
	s.Equal(http.StatusOK, logout.StatusCode)
	s.Equal(before.RefreshToken, after.RefreshToken)
	s.Equal(before.RefreshToken, reopened.LocalKey())

	info, err := os.Stat(filepath.Join(g.directory, "sync-key"))
	s.Require().NoError(err)
	s.Equal(os.FileMode(0o600), info.Mode().Perm())

	// Act
	anonymous := s.request(g, http.MethodGet, "/graphs", "__Host-logseq="+after.RefreshToken, "")

	// Assert
	s.Equal(http.StatusUnauthorized, anonymous.StatusCode)
}

func (s *gatewaySuite) TestSessionSeparatesTenantsAndNeverExposesProviderCredentials() {
	// Arrange
	p := s.provider(alice)
	personal := s.gateway(
		p,
		"personal",
		modelidentity.Policy{UserID: alice},
	)
	other := s.gateway(
		p,
		"other",
		modelidentity.Policy{UserID: bob},
	)
	cookie := s.login(personal, p)
	// Act
	allowed := s.request(personal, http.MethodGet, "/selfhost/session", cookie, "")
	foreign := s.request(other, http.MethodGet, "/graphs", cookie, "")

	var tokens gen.Tokens
	s.Require().NoError(json.NewDecoder(allowed.Body).Decode(&tokens))
	// Assert
	s.Equal(http.StatusOK, allowed.StatusCode)
	s.Equal(http.StatusUnauthorized, foreign.StatusCode)
	s.NotContains(tokens.RefreshToken, "provider")
	verifier := coreoidc.NewVerifier(
		personal.origin+"/selfhost/",
		coreoidc.NewRemoteKeySet(s.T().Context(), personal.server.URL+"/selfhost/jwks"),
		&coreoidc.Config{ClientID: "personal"},
	)
	verified, err := verifier.Verify(s.T().Context(), tokens.IdToken)
	s.Require().NoError(err)
	s.Equal(alice, verified.Subject)
	foreignVerifier := coreoidc.NewVerifier(
		other.origin+"/selfhost/",
		coreoidc.NewRemoteKeySet(s.T().Context(), other.server.URL+"/selfhost/jwks"),
		&coreoidc.Config{ClientID: "other"},
	)
	_, err = foreignVerifier.Verify(s.T().Context(), tokens.IdToken)
	s.Require().Error(err)
}

func (s *gatewaySuite) TestSessionFilesAreEncryptedAndTamperingDeniesAccess() {
	// Arrange
	p := s.provider(alice)
	g := s.gateway(p, "personal", modelidentity.Policy{UserID: alice})
	cookie := s.login(g, p)

	var record string

	root := filepath.Dir(s.T().TempDir())
	_ = filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && strings.HasSuffix(path, ".session") {
			record = path
		}

		return nil
	})

	s.Require().NotEmpty(record)
	data, err := os.ReadFile(record)
	s.Require().NoError(err)
	s.NotContains(string(data), "provider-refresh-secret")
	s.NotContains(record, strings.TrimPrefix(cookie, "__Host-logseq="))

	data[len(data)-1] ^= 0xff
	s.Require().NoError(os.WriteFile(record, data, 0o600))
	// Act
	response := s.request(g, http.MethodGet, "/graphs", cookie, "")
	// Assert
	s.Equal(http.StatusUnauthorized, response.StatusCode)
}
