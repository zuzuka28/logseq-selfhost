package integration_test

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"

	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
	repositoryprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/repository/profile"
)

func profileKey(key string) string { return base64.RawURLEncoding.EncodeToString([]byte(key)) }

func (s *gatewaySuite) profileRequest(g *gateFixture, method, path, cookie, body string) *http.Response {
	s.T().Helper()
	request, err := http.NewRequestWithContext(
		s.T().Context(), method, g.server.URL+path, strings.NewReader(body),
	)
	s.Require().NoError(err)
	origin, err := url.Parse(g.origin)
	s.Require().NoError(err)

	request.Host = origin.Host
	request.Header.Set("Cookie", cookie)
	request.Header.Set("Origin", g.origin)
	request.Header.Set("Content-Type", "application/json")
	response, err := g.server.Client().Do(request)
	s.Require().NoError(err)
	s.T().Cleanup(func() { _ = response.Body.Close() })

	return response
}

func (s *gatewaySuite) TestPluginProfilesPersistAcrossLogoutAndRepositoryRestart() {
	// Arrange
	p := s.provider(alice, []string{"family"})
	g := s.gateway(p, "family", modelidentity.Policy{Type: "shared", Groups: []string{"family"}})
	cookie := s.login(g, p)
	path := "/selfhost/profile/installed/" + profileKey("sample-plugin")
	payload := `{"key":"sample-plugin","url":"sample/plugin","webPkg":{"version":"1.0"}}`
	before := s.request(g, http.MethodGet, "/selfhost/session", cookie, "")

	var tokenBefore struct {
		Refresh string `json:"refresh_token"`
	}
	s.Require().NoError(json.NewDecoder(before.Body).Decode(&tokenBefore))
	// Act
	saved := s.profileRequest(g, http.MethodPut, path, cookie, payload)
	logout := s.request(g, http.MethodPost, "/selfhost/logout", cookie, g.origin)
	cookieAgain := s.login(g, p)
	restored := s.request(g, http.MethodGet, path, cookieAgain, "")
	data, err := io.ReadAll(restored.Body)
	after := s.request(g, http.MethodGet, "/selfhost/session", cookieAgain, "")

	var tokenAfter struct {
		Refresh string `json:"refresh_token"`
	}
	s.Require().NoError(json.NewDecoder(after.Body).Decode(&tokenAfter))
	// Assert
	s.Require().NoError(err)
	s.Equal(http.StatusNoContent, saved.StatusCode)
	s.Equal(http.StatusOK, logout.StatusCode)
	s.Contains(logout.Header.Get("Clear-Site-Data"), "storage")
	s.Equal(http.StatusOK, restored.StatusCode)
	s.JSONEq(payload, string(data))
	s.Equal(tokenBefore.Refresh, tokenAfter.Refresh)
	s.NotEmpty(tokenAfter.Refresh)
	collection := s.request(g, http.MethodGet, "/selfhost/profile/installed", cookieAgain, "")

	var installed map[string]json.RawMessage
	s.Require().NoError(json.NewDecoder(collection.Body).Decode(&installed))
	s.Require().Len(installed, 1)
	s.JSONEq(payload, string(installed[profileKey("sample-plugin")]))
	preferences := s.request(g, http.MethodGet, "/selfhost/profile/preferences", cookieAgain, "")

	var visible map[string]json.RawMessage
	s.Require().NoError(json.NewDecoder(preferences.Body).Decode(&visible))
	s.Empty(visible, "internal encryption marker must never be exposed as plugin preferences")

	reopened, err := repositoryprofile.NewRepository(g.directory + "/users")
	s.Require().NoError(err)
	document, err := reopened.Fetch(s.T().Context(), modelprofile.FetchRepositoryQuery{
		Address: modelprofile.Address{
			UserID: alice, Category: modelprofile.Installed, Key: profileKey("sample-plugin"),
		},
	})
	s.Require().NoError(err)
	s.JSONEq(payload, string(document.Data))
}

func (s *gatewaySuite) TestPluginProfilesSeparateUsersAndTenants() {
	// Arrange
	p := s.provider(alice, []string{"family"})
	g := s.gateway(p, "family", modelidentity.Policy{Type: "shared", Groups: []string{"family"}})
	aliceCookie := s.login(g, p)
	path := "/selfhost/profile/settings/" + profileKey("fixture")
	saved := s.profileRequest(g, http.MethodPut, path, aliceCookie, `{"answer":42}`)
	s.Require().Equal(http.StatusNoContent, saved.StatusCode)
	p.mutex.Lock()
	p.userID = bob
	p.mutex.Unlock()
	bobCookie := s.login(g, p)
	// Act
	bobRead := s.request(g, http.MethodGet, path, bobCookie, "")
	bobWrite := s.profileRequest(g, http.MethodPut, path, bobCookie, `{"answer":7,"userId":"`+alice+`"}`)
	aliceRead := s.request(g, http.MethodGet, path, aliceCookie, "")
	aliceData, err := io.ReadAll(aliceRead.Body)
	// Assert
	s.Require().NoError(err)
	s.Equal(http.StatusNotFound, bobRead.StatusCode)
	s.Equal(http.StatusNoContent, bobWrite.StatusCode)
	s.JSONEq(`{"answer":42}`, string(aliceData))
	// Arrange
	p.mutex.Lock()
	p.userID = alice
	p.mutex.Unlock()
	other := s.gateway(p, "other", modelidentity.Policy{Type: "personal", UserIDs: []string{alice}})
	otherCookie := s.login(other, p)
	// Act
	foreign := s.request(other, http.MethodGet, path, otherCookie, "")
	// Assert
	s.Equal(http.StatusNotFound, foreign.StatusCode)
}

func (s *gatewaySuite) TestPluginProfileCollectionsArePrivateAndValidateWrites() {
	// Arrange
	p := s.provider(alice, nil)
	g := s.gateway(p, "alice", modelidentity.Policy{Type: "personal", UserIDs: []string{alice}})
	cookie := s.login(g, p)
	// Act
	anonymous := s.request(g, http.MethodGet, "/selfhost/profile/installed", "", "")
	invalid := s.profileRequest(g, http.MethodPut, "/selfhost/profile/sessions/key", cookie, `{}`)
	reserved := s.profileRequest(g, http.MethodPut, "/selfhost/profile/preferences/__sync_key", cookie, `{}`)
	oversizedBody := `{"x":"` + strings.Repeat("a", 2*1024*1024) + `"}`
	oversized := s.profileRequest(g, http.MethodPut, "/selfhost/profile/settings/key", cookie, oversizedBody)
	saved := s.profileRequest(g, http.MethodPut, "/selfhost/profile/storage/key", cookie, `{"data":"hello"}`)
	removed := s.profileRequest(g, http.MethodDelete, "/selfhost/profile/storage/key", cookie, "")
	missing := s.request(g, http.MethodGet, "/selfhost/profile/storage/key", cookie, "")
	// Assert
	s.Equal(http.StatusUnauthorized, anonymous.StatusCode)
	s.Equal(http.StatusBadRequest, invalid.StatusCode)
	s.Equal(http.StatusBadRequest, reserved.StatusCode)
	s.Equal(http.StatusBadRequest, oversized.StatusCode)
	s.Equal(http.StatusNoContent, saved.StatusCode)
	s.Equal(http.StatusNoContent, removed.StatusCode)
	s.Equal(http.StatusNotFound, missing.StatusCode)
}
