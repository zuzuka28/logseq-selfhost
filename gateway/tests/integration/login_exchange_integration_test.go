package integration_test

import (
	"net/http"
	"net/url"

	"github.com/golang-jwt/jwt/v5"
	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
)

func (s *gatewaySuite) TestLoginRejectsInvalidStateAndCallbackReplay() {
	// Arrange
	p := s.provider(alice, nil)
	g := s.gateway(p, "alice", modelidentity.Policy{Type: "personal", UserIDs: []string{alice}})
	begin := s.request(g, http.MethodGet, "/selfhost/login", "", "")
	authorization, err := url.Parse(begin.Header.Get("Location"))
	s.Require().NoError(err)

	path := "/selfhost/callback?code=test-code&state=" + url.QueryEscape(
		authorization.Query().Get("state"),
	)
	// Act
	wrong := s.request(g, http.MethodGet, path, "", "")
	// Assert
	s.Equal(http.StatusForbidden, wrong.StatusCode)
	// Arrange
	p.mutex.Lock()
	p.nonce = authorization.Query().Get("nonce")
	p.mutex.Unlock()
	// Act
	valid := s.request(g, http.MethodGet, path, begin.Cookies()[0].String(), "")
	replay := s.request(g, http.MethodGet, path, begin.Cookies()[0].String(), "")
	// Assert
	s.Equal(http.StatusFound, valid.StatusCode)
	s.Equal(http.StatusForbidden, replay.StatusCode)
}

func (s *gatewaySuite) TestLoginRejectsForeignUsersAndInvalidOIDCClaims() {
	tests := []struct {
		name   string
		user   string
		claims jwt.MapClaims
	}{
		{"foreign personal owner", bob, nil},
		{"wrong audience", alice, jwt.MapClaims{"aud": "another-client"}},
		{"wrong issuer", alice, jwt.MapClaims{"iss": "https://foreign.example.com"}},
		{"expired ID token", alice, jwt.MapClaims{"exp": 1}},
		{"wrong nonce", alice, jwt.MapClaims{"nonce": "wrong"}},
		{"missing immutable identity", alice, jwt.MapClaims{"logseq_user_id": ""}},
	}
	for _, test := range tests {
		s.Run(test.name, func() {
			// Arrange
			p := s.provider(test.user, nil)
			p.claimsOverride = test.claims
			g := s.gateway(
				p,
				"alice",
				modelidentity.Policy{Type: "personal", UserIDs: []string{alice}},
			)
			begin := s.request(g, http.MethodGet, "/selfhost/login", "", "")
			authorization, err := url.Parse(begin.Header.Get("Location"))
			s.Require().NoError(err)
			p.mutex.Lock()
			p.nonce = authorization.Query().Get("nonce")
			p.mutex.Unlock()
			// Act
			response := s.request(g, http.MethodGet, "/selfhost/callback?code=test-code&state="+
				url.QueryEscape(
					authorization.Query().Get("state"),
				), begin.Cookies()[0].String(), "")
			// Assert
			s.Equal(http.StatusForbidden, response.StatusCode)
		})
	}
}
