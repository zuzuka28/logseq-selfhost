package integration_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"

	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
)

func (s *gatewaySuite) TestRequestValidationPrecedesSessionAuthorization() {
	// Arrange
	p := s.provider(alice)
	g := s.gateway(p, "personal", modelidentity.Policy{UserID: alice})
	public, err := url.Parse(g.origin)
	s.Require().NoError(err)

	tests := []struct {
		name   string
		method string
		path   string
		host   string
		origin string
		status int
	}{
		{
			"host before path and origin", http.MethodGet,
			"/graphs/%2Fprivate", "foreign.example",
			"https://foreign.example", http.StatusMisdirectedRequest,
		},
		{
			"path before origin", http.MethodGet,
			"/graphs/%2Fprivate", public.Host,
			"https://foreign.example", http.StatusBadRequest,
		},
		{
			"origin before session", http.MethodGet,
			"/graphs", public.Host,
			"https://foreign.example", http.StatusForbidden,
		},
		{"API requires session", http.MethodGet, "/graphs", public.Host, g.origin, http.StatusUnauthorized},
		{"frontend redirects to login", http.MethodGet, "/", public.Host, g.origin, http.StatusFound},
		{
			"public health bypasses tenant validation", http.MethodGet,
			"/healthz", "foreign.example",
			"https://foreign.example", http.StatusOK,
		},
		{
			"health bypass requires GET", http.MethodPost,
			"/healthz", "foreign.example",
			g.origin, http.StatusMisdirectedRequest,
		},
	}
	for _, test := range tests {
		s.Run(test.name, func() {
			request := httptest.NewRequestWithContext(s.T().Context(), test.method, g.origin+test.path, nil)
			request.Host = test.host
			request.Header.Set("Origin", test.origin)

			response := httptest.NewRecorder()
			// Act
			g.handler.ServeHTTP(response, request)
			// Assert
			s.Equal(test.status, response.Code)
			s.Equal("no-store", response.Header().Get("Cache-Control"))
			s.Equal("nosniff", response.Header().Get("X-Content-Type-Options"))
		})
	}
}

func (s *gatewaySuite) TestOrderedRoutesRespectPathSegmentBoundaries() {
	// Arrange
	p := s.provider(alice)
	g := s.gateway(p, "personal", modelidentity.Policy{UserID: alice})
	cookie := s.login(g, p)

	tests := []struct {
		path   string
		status int
		signed bool
	}{
		{"/graphs", http.StatusOK, true},
		{"/graphs/graph-id", http.StatusOK, true},
		{"/graphs-extra", http.StatusOK, false},
		{"/assets/plugin-file", http.StatusOK, true},
		{"/assets-extra", http.StatusOK, false},
		{"/admin", http.StatusNotFound, false},
		{"/admin/internal", http.StatusNotFound, false},
		{"/administrator", http.StatusOK, false},
		{"/selfhost/unknown", http.StatusNotFound, false},
	}
	for _, test := range tests {
		s.Run(test.path, func() {
			// Act
			response := s.request(g, http.MethodGet, test.path, cookie, g.origin)
			// Assert
			s.Require().Equal(test.status, response.StatusCode)

			if test.status != http.StatusOK {
				return
			}

			var upstream map[string]string

			s.Require().NoError(json.NewDecoder(response.Body).Decode(&upstream))
			s.Equal(test.signed, upstream["authorization"] != "")
		})
	}
}
