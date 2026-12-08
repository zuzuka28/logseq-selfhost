package integration_test

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/suite"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web"
	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
	modelspace "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/space"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/repository/assetgrant"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/repository/bridge"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/repository/oidc"
	repositoryasset "github.com/zuzuka28/logseq-selfhost/gateway/internal/repository/pluginasset"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/repository/pluginfile"
	repositoryprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/repository/profile"
	repositorysession "github.com/zuzuka28/logseq-selfhost/gateway/internal/repository/session"
	serviceasset "github.com/zuzuka28/logseq-selfhost/gateway/internal/service/pluginasset"
	serviceprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/service/profile"
	servicesession "github.com/zuzuka28/logseq-selfhost/gateway/internal/service/session"
	servicespace "github.com/zuzuka28/logseq-selfhost/gateway/internal/service/space"
)

const alice = "00000000-0000-4000-8000-000000000001"
const bob = "00000000-0000-4000-8000-000000000002"

type (
	gatewaySuite    struct{ suite.Suite }
	providerFixture struct {
		server         *httptest.Server
		key            *rsa.PrivateKey
		mutex          sync.Mutex
		userID         string
		groups         []string
		nonce          string
		claimsOverride jwt.MapClaims
	}
	gateFixture struct {
		handler   *web.Handler
		server    *httptest.Server
		origin    string
		directory string
		store     *repositorysession.Repository
		signer    *bridge.Repository
	}
)

func TestGatewayIntegration(t *testing.T) { t.Parallel(); suite.Run(t, new(gatewaySuite)) }

func (s *gatewaySuite) provider(userID string, groups []string) *providerFixture {
	s.T().Helper()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	s.Require().NoError(err)

	p := &providerFixture{key: key, userID: userID, groups: groups}
	p.server = httptest.NewTLSServer(http.HandlerFunc(p.serveHTTP))
	s.T().Cleanup(p.server.Close)

	return p
}

func (p *providerFixture) serveHTTP(w http.ResponseWriter, r *http.Request) {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	w.Header().Set("Content-Type", "application/json")

	switch r.URL.Path {
	case "/authorize":
		p.nonce = r.URL.Query().Get("nonce")
		callback, _ := url.Parse(r.URL.Query().Get("redirect_uri"))
		query := callback.Query()
		query.Set("code", "test-code")
		query.Set("state", r.URL.Query().Get("state"))
		callback.RawQuery = query.Encode()
		http.Redirect(w, r, callback.String(), http.StatusFound)

	case "/.well-known/openid-configuration":
		_ = json.NewEncoder(w).
			Encode(map[string]any{
				"issuer":                                p.server.URL,
				"authorization_endpoint":                p.server.URL + "/authorize",
				"token_endpoint":                        p.server.URL + "/token",
				"jwks_uri":                              p.server.URL + "/jwks",
				"revocation_endpoint":                   p.server.URL + "/revoke",
				"id_token_signing_alg_values_supported": []string{"RS256"},
			})

	case "/jwks":
		_ = json.NewEncoder(w).
			Encode(map[string]any{"keys": []map[string]string{
				{
					"kty": "RSA",
					"kid": "test",
					"alg": "RS256",
					"use": "sig",
					"n":   base64.RawURLEncoding.EncodeToString(p.key.N.Bytes()),
					"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(p.key.E)).Bytes()),
				},
			}})

	case "/token":
		_ = r.ParseForm()
		if r.Form.Get("client_id") != "logseq-test" ||
			r.Form.Get("client_secret") != "test-secret" {
			http.Error(w, "invalid_client", http.StatusUnauthorized)
			return
		}

		claims := jwt.MapClaims{
			"iss":                p.server.URL,
			"aud":                "logseq-test",
			"sub":                "subject-" + p.userID,
			"logseq_user_id":     p.userID,
			"preferred_username": "test-user",
			"email":              "user@example.com",
			"email_verified":     true,
			"groups":             p.groups,
			"nonce":              p.nonce,
			"iat":                time.Now().Unix(),
			"exp":                time.Now().Add(time.Hour).Unix(),
		}
		maps.Copy(claims, p.claimsOverride)

		token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
		token.Header["kid"] = "test"
		signed, _ := token.SignedString(p.key)
		_ = json.NewEncoder(w).
			Encode(map[string]any{
				"id_token":      signed,
				"access_token":  "provider-access-secret",
				"refresh_token": "provider-refresh-secret",
				"expires_in":    3600,
				"token_type":    "Bearer",
			})

	case "/revoke":
		w.WriteHeader(http.StatusOK)

	default:
		http.NotFound(w, r)
	}
}

func (s *gatewaySuite) gateway(
	p *providerFixture,
	tenant string,
	policy modelidentity.Policy,
) *gateFixture {
	s.T().Helper()
	return s.gatewayWithCatalog(p, tenant, policy, nil)
}

func (s *gatewaySuite) gatewayWithCatalog(
	p *providerFixture,
	tenant string,
	policy modelidentity.Policy,
	spaces []modelspace.Space,
) *gateFixture {
	s.T().Helper()

	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
			connection, buffer, err := http.NewResponseController(w).Hijack()
			if err != nil {
				return
			}
			defer connection.Close()

			key := r.Header.Get("Sec-WebSocket-Key") + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"
			digest := sha1.Sum([]byte(key))
			_, _ = fmt.Fprintf(
				buffer,
				"HTTP/1.1 101 Switching Protocols\r\nConnection: Upgrade\r\n"+
					"Upgrade: websocket\r\nSec-WebSocket-Accept: %s\r\n\r\n",
				base64.StdEncoding.EncodeToString(digest[:]),
			)
			_ = buffer.Flush()
			_, _ = io.Copy(io.Discard, connection)

			return
		}

		_ = json.NewEncoder(w).
			Encode(map[string]string{
				"authorization": r.Header.Get("Authorization"),
				"admin":         r.Header.Get("X-Db-Sync-Admin-Token"),
				"cookie":        r.Header.Get("Cookie"),
				"token":         r.URL.Query().Get("token"),
			})
	}))
	s.T().Cleanup(backend.Close)
	directory := s.T().TempDir()
	store, err := repositorysession.NewRepository(
		directory+"/sessions",
		[]byte(strings.Repeat("a", 32)),
	)
	s.Require().NoError(err)

	origin := "https://" + tenant + ".notes.example.com"
	provider, err := oidc.NewRepository(
		s.T().Context(),
		oidc.Opts{
			Issuer:       p.server.URL,
			ClientID:     "logseq-test",
			ClientSecret: "test-secret",
			RedirectURL:  origin + "/selfhost/callback",
		},
		p.server.Client(),
	)
	s.Require().NoError(err)
	service, err := servicesession.NewService(store, provider, policy, time.Now)
	s.Require().NoError(err)
	signer, err := bridge.NewRepository(directory, tenant, origin+"/selfhost/", time.Now)
	s.Require().NoError(err)
	catalog, err := servicespace.NewService(spaces)
	s.Require().NoError(err)

	profileStore, err := repositoryprofile.NewRepository(directory + "/users")
	s.Require().NoError(err)

	transport, ok := p.server.Client().Transport.(*http.Transport)
	s.Require().True(ok)

	assetFiles, err := pluginfile.NewRepository(directory + "/plugin-assets")
	s.Require().NoError(err)

	assetClient := repositoryasset.NewClient(repositoryasset.NetworkOpts{
		Roots:           transport.TLSClientConfig.RootCAs,
		AllowedNetworks: []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8")},
	})
	assetStore := repositoryasset.NewRepository(assetClient)

	grants, err := assetgrant.NewRepository([]byte(strings.Repeat(tenant[:1], 32)))
	s.Require().NoError(err)

	handler, err := web.NewHandler(
		web.Opts{PublicURL: origin, TenantID: tenant, WebURL: backend.URL,
			SyncURL: backend.URL, Portal: len(spaces) > 0},
		web.Dependencies{
			Session: service, Token: signer, Space: catalog, Profile: serviceprofile.NewService(profileStore),
			Asset: serviceasset.NewService(assetStore, assetFiles, grants, service),
		},
		slog.New(slog.DiscardHandler),
	)
	s.Require().NoError(err)

	server := httptest.NewServer(handler)
	s.T().Cleanup(server.Close)

	return &gateFixture{
		handler:   handler,
		server:    server,
		origin:    origin,
		directory: directory,
		store:     store,
		signer:    signer,
	}
}

func (s *gatewaySuite) request(g *gateFixture, method, path, cookie, origin string) *http.Response {
	s.T().Helper()
	req, err := http.NewRequestWithContext(s.T().Context(), method, g.server.URL+path, nil)
	s.Require().NoError(err)

	public, _ := url.Parse(g.origin)

	req.Host = public.Host
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}

	if origin != "" {
		req.Header.Set("Origin", origin)
	}

	client := &http.Client{
		Timeout:       5 * time.Second,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse },
	}
	response, err := client.Do(req)
	s.Require().NoError(err)
	s.T().Cleanup(func() { _ = response.Body.Close() })

	return response
}

func (s *gatewaySuite) login(g *gateFixture, p *providerFixture) string {
	s.T().Helper()
	begin := s.request(g, http.MethodGet, "/selfhost/login", "", "")
	s.Require().Equal(http.StatusFound, begin.StatusCode)
	authorization, err := url.Parse(begin.Header.Get("Location"))
	s.Require().NoError(err)
	s.Require().Equal("S256", authorization.Query().Get("code_challenge_method"))
	p.mutex.Lock()
	p.nonce = authorization.Query().Get("nonce")
	p.mutex.Unlock()

	callback := s.request(
		g,
		http.MethodGet,
		"/selfhost/callback?code=test-code&state="+url.QueryEscape(
			authorization.Query().Get("state"),
		),
		begin.Cookies()[0].String(),
		"",
	)
	s.Require().Equal(http.StatusFound, callback.StatusCode)

	for _, cookie := range callback.Cookies() {
		if cookie.Name == "__Host-logseq" {
			s.Require().True(cookie.HttpOnly)
			s.Require().True(cookie.Secure)
			s.Require().Empty(cookie.Domain)

			return cookie.Name + "=" + cookie.Value
		}
	}

	s.FailNow("missing session cookie")

	return ""
}
