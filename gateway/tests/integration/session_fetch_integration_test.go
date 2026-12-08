package integration_test

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	coreoidc "github.com/coreos/go-oidc/v3/oidc"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/gen"
	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
)

func (s *gatewaySuite) TestSessionSeparatesTenantsAndNeverExposesProviderCredentials() {
	// Arrange
	p := s.provider(alice, []string{"logseq-family"})
	personal := s.gateway(
		p,
		"personal",
		modelidentity.Policy{Type: "personal", UserIDs: []string{alice}},
	)
	family := s.gateway(
		p,
		"family",
		modelidentity.Policy{Type: "shared", Groups: []string{"logseq-family"}},
	)
	cookie := s.login(personal, p)
	// Act
	allowed := s.request(personal, http.MethodGet, "/selfhost/session", cookie, "")
	foreign := s.request(family, http.MethodGet, "/graphs", cookie, "")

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
		family.origin+"/selfhost/",
		coreoidc.NewRemoteKeySet(s.T().Context(), family.server.URL+"/selfhost/jwks"),
		&coreoidc.Config{ClientID: "family"},
	)
	_, err = foreignVerifier.Verify(s.T().Context(), tokens.IdToken)
	s.Require().Error(err)
}

func (s *gatewaySuite) TestSessionFilesAreEncryptedAndTamperingDeniesAccess() {
	// Arrange
	p := s.provider(alice, nil)
	g := s.gateway(p, "personal", modelidentity.Policy{Type: "personal", UserIDs: []string{alice}})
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
