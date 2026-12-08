package integration_test

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"

	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
	modelasset "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/pluginasset"
	repositoryasset "github.com/zuzuka28/logseq-selfhost/gateway/internal/repository/pluginasset"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/repository/pluginfile"
)

func (s *gatewaySuite) TestPluginAssetsPersistAndAreRevokedWithTheirSession() {
	// Arrange
	p := s.provider(alice, nil)
	g := s.gateway(p, "alice", modelidentity.Policy{Type: "personal", UserIDs: []string{alice}})
	cookie := s.login(g, p)
	grantResponse := s.request(g, http.MethodGet, "/selfhost/plugin-grant", cookie, "")

	var grant struct {
		Grant string `json:"grant"`
	}
	s.Require().NoError(json.NewDecoder(grantResponse.Body).Decode(&grant))

	var hits atomic.Int32

	source := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		s.Empty(r.Header.Get("Authorization"))
		s.Empty(r.Header.Get("Cookie"))
		w.Header().Set("Content-Type", "application/javascript")
		_, _ = io.WriteString(w, "window.fixturePlugin = true;")
	}))
	s.T().Cleanup(source.Close)
	base, err := json.Marshal(map[string]string{"url": source.URL + "/plugin", "version": "1.0"})
	s.Require().NoError(err)

	assetPath := "/selfhost/plugin-assets/" + grant.Grant + "/" +
		base64.RawURLEncoding.EncodeToString(base) + "/dist/index.js"
	// Act
	initial := s.request(g, http.MethodGet, assetPath+"?__v__=first-load", "", "null")
	first, err := io.ReadAll(initial.Body)
	s.Require().NoError(err)
	source.Close()

	cached := s.request(g, http.MethodGet, assetPath+"?__v__=next-load", "", "null")
	second, err := io.ReadAll(cached.Body)
	// Assert
	s.Require().NoError(err)
	s.Equal(http.StatusOK, initial.StatusCode)
	s.Equal(http.StatusOK, cached.StatusCode)
	s.Equal("window.fixturePlugin = true;", string(first))
	s.Equal(string(first), string(second))
	s.Equal(int32(1), hits.Load())
	s.Equal("*", cached.Header.Get("Access-Control-Allow-Origin"))

	decoded, err := base64.RawURLEncoding.DecodeString(grant.Grant)
	s.Require().NoError(err)
	s.NotContains(string(decoded), strings.TrimPrefix(cookie, "__Host-logseq="))

	files, err := pluginfile.NewRepository(g.directory + "/plugin-assets")
	s.Require().NoError(err)
	restored, err := files.Fetch(s.T().Context(), modelasset.FetchRepositoryQuery{
		UserID: alice, URL: source.URL + "/plugin/dist/index.js", Version: "1.0",
	})
	s.Require().NoError(err)
	s.Equal(string(first), string(restored.Data))
	_, err = files.Fetch(s.T().Context(), modelasset.FetchRepositoryQuery{
		UserID: bob, URL: source.URL + "/plugin/dist/index.js", Version: "1.0",
	})
	s.Require().ErrorIs(err, modelasset.ErrNotFound)
	// Act
	api := s.request(g, http.MethodGet, "/graphs", "__Host-logseq="+grant.Grant, "")
	logout := s.request(g, http.MethodPost, "/selfhost/logout", cookie, g.origin)
	revoked := s.request(g, http.MethodGet, assetPath, "", "null")
	// Assert
	s.Equal(http.StatusUnauthorized, api.StatusCode)
	s.Equal(http.StatusOK, logout.StatusCode)
	s.Equal(http.StatusForbidden, revoked.StatusCode)
}

func (s *gatewaySuite) TestPluginDownloadsRejectPrivateNetworksAndInsecureURLs() {
	// Arrange
	repository := repositoryasset.NewRepository(repositoryasset.NewClient(repositoryasset.NetworkOpts{}))
	// Act / Assert
	for _, target := range []string{
		"http://example.com/index.js", "https://127.0.0.1/index.js",
		"https://169.254.169.254/latest/meta-data", "https://[::1]/index.js",
	} {
		_, err := repository.Fetch(s.T().Context(), modelasset.FetchRepositoryQuery{
			UserID: alice, URL: target,
		})
		s.Require().Error(err, target)
	}
}
