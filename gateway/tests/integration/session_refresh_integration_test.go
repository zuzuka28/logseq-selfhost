package integration_test

import (
	"net/http"
	"strings"
	"time"

	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
	modelsession "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/session"
)

func (s *gatewaySuite) TestRefreshRevokesRemovedGroupMembers() {
	// Arrange
	p := s.provider(alice, []string{"logseq-family"})
	g := s.gateway(
		p,
		"family",
		modelidentity.Policy{Type: "shared", Groups: []string{"logseq-family"}},
	)
	cookie := s.login(g, p)
	id := strings.TrimPrefix(cookie, "__Host-logseq=")
	current, err := g.store.Fetch(s.T().Context(), modelsession.FetchRepositoryQuery{ID: id})
	s.Require().NoError(err)

	current.RefreshAt = time.Now().Add(-time.Minute)
	s.Require().
		NoError(g.store.Save(s.T().Context(), modelsession.SaveRepositoryCommand{ID: id, Session: *current}))
	p.mutex.Lock()
	p.groups = nil
	p.mutex.Unlock()
	// Act
	response := s.request(g, http.MethodGet, "/graphs", cookie, "")
	// Assert
	s.Equal(http.StatusUnauthorized, response.StatusCode)
	_, err = g.store.Fetch(s.T().Context(), modelsession.FetchRepositoryQuery{ID: id})
	s.Require().ErrorIs(err, modelsession.ErrNotFound)
}

func (s *gatewaySuite) TestRefreshRequiresCookieAndExactOrigin() {
	// Arrange
	p := s.provider(alice, nil)
	g := s.gateway(p, "personal", modelidentity.Policy{Type: "personal", UserIDs: []string{alice}})
	cookie := s.login(g, p)
	// Act
	allowed := s.request(g, http.MethodPost, "/selfhost/token", cookie, g.origin)
	foreign := s.request(
		g,
		http.MethodPost,
		"/selfhost/token",
		cookie,
		"https://foreign.example.com",
	)
	anonymous := s.request(g, http.MethodPost, "/selfhost/token", "", g.origin)
	// Assert
	s.Equal(http.StatusOK, allowed.StatusCode)
	s.Equal(http.StatusForbidden, foreign.StatusCode)
	s.Equal(http.StatusUnauthorized, anonymous.StatusCode)
}
