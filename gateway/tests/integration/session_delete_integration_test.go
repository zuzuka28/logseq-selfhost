package integration_test

import (
	"net/http"

	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
)

func (s *gatewaySuite) TestLogoutRevokesSessionAndClearsBrowserData() {
	// Arrange
	p := s.provider(alice)
	g := s.gateway(p, "personal", modelidentity.Policy{UserID: alice})
	cookie := s.login(g, p)
	// Act
	logout := s.request(g, http.MethodPost, "/selfhost/logout", cookie, g.origin)
	after := s.request(g, http.MethodGet, "/graphs", cookie, "")
	// Assert
	s.Equal(http.StatusOK, logout.StatusCode)
	s.Contains(logout.Header.Get("Clear-Site-Data"), `"storage"`)
	s.Equal(http.StatusUnauthorized, after.StatusCode)
}
