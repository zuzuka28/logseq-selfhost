package integration_test

import (
	"io"
	"net/http"
	"strings"
	"time"

	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
	modelsession "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/session"
	modelspace "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/space"
)

func (s *gatewaySuite) TestPortalListsOnlyAuthorizedSpacesAndKeepsTenantSessionsSeparate() {
	// Arrange
	p := s.provider(alice, []string{"access-logseq", "logseq-family"})
	portal := s.gatewayWithCatalog(p, "portal", modelidentity.Policy{
		Type: "shared", Groups: []string{"access-logseq"},
	}, []modelspace.Space{
		{ID: "alice", Name: "Personal", URL: "https://alice.notes.example.com",
			Policy: modelidentity.Policy{Type: "personal", UserIDs: []string{alice}}},
		{ID: "bob", Name: "Other user", URL: "https://bob.notes.example.com",
			Policy: modelidentity.Policy{Type: "personal", UserIDs: []string{bob}}},
		{ID: "family", Name: "Family <script>", URL: "https://family.notes.example.com",
			Policy: modelidentity.Policy{Type: "shared", Groups: []string{"logseq-family"}}},
	})
	personal := s.gateway(p, "alice", modelidentity.Policy{Type: "personal", UserIDs: []string{alice}})
	// Act
	anonymous := s.request(portal, http.MethodGet, "/", "", "")
	cookie := s.login(portal, p)
	root := s.request(portal, http.MethodGet, "/", cookie, "")
	response := s.request(portal, http.MethodGet, "/selfhost/spaces", cookie, "")
	body, err := io.ReadAll(response.Body)
	s.Require().NoError(err)
	foreign := s.request(personal, http.MethodGet, "/selfhost/session", cookie, "")
	// Assert
	s.Equal(http.StatusFound, anonymous.StatusCode)
	s.Equal("/selfhost/login", anonymous.Header.Get("Location"))
	s.Equal("/selfhost/spaces", root.Header.Get("Location"))
	s.Equal(http.StatusOK, response.StatusCode)
	s.Contains(string(body), "https://alice.notes.example.com")
	s.Contains(string(body), "https://family.notes.example.com")
	s.NotContains(string(body), "https://bob.notes.example.com")
	s.NotContains(string(body), "<script>")
	s.Equal("no-store", response.Header.Get("Cache-Control"))
	s.Equal(http.StatusUnauthorized, foreign.StatusCode)

	for _, path := range []string{"/graphs", "/js/main.js", "/selfhost/session", "/selfhost/jwks"} {
		blocked := s.request(portal, http.MethodGet, path, cookie, "")
		s.Equal(http.StatusNotFound, blocked.StatusCode, path)
	}
}

func (s *gatewaySuite) TestPortalRefreshRemovesSpacesAfterGroupRevocation() {
	// Arrange
	p := s.provider(alice, []string{"access-logseq", "logseq-family"})
	portal := s.gatewayWithCatalog(p, "portal", modelidentity.Policy{
		Type: "shared", Groups: []string{"access-logseq"},
	}, []modelspace.Space{
		{ID: "family", Name: "Family", URL: "https://family.notes.example.com",
			Policy: modelidentity.Policy{Type: "shared", Groups: []string{"logseq-family"}}},
	})
	cookie := s.login(portal, p)
	id := strings.TrimPrefix(cookie, "__Host-logseq=")
	current, err := portal.store.Fetch(s.T().Context(), modelsession.FetchRepositoryQuery{ID: id})
	s.Require().NoError(err)

	current.RefreshAt = time.Now().Add(-time.Minute)
	s.Require().NoError(portal.store.Save(s.T().Context(), modelsession.SaveRepositoryCommand{
		ID: id, Session: *current,
	}))
	p.mutex.Lock()
	p.groups = []string{"access-logseq"}
	p.mutex.Unlock()
	// Act
	response := s.request(portal, http.MethodGet, "/selfhost/spaces", cookie, "")
	body, err := io.ReadAll(response.Body)
	// Assert
	s.Require().NoError(err)
	s.Equal(http.StatusOK, response.StatusCode)
	s.NotContains(string(body), "https://family.notes.example.com")
	s.Contains(string(body), "No spaces available")
}
