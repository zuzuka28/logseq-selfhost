//go:build browser_integration

package integration_test

import (
	"context"
	"encoding/base64"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/suite"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/config"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/provider"
)

type browserSuite struct{ suite.Suite }

//nolint:paralleltest // Installs a temporary OIDC trust transport for the production composition.
func TestLogseqBrowser(t *testing.T) { suite.Run(t, new(browserSuite)) }

func (s *browserSuite) TestNamedGraphsAndPluginPersistenceAfterFreshLogin() {
	// Arrange: production wiring, disposable storage, real web and sync images.
	fixture := &gatewaySuite{}
	fixture.SetT(s.T())
	identity := fixture.provider(alice)

	trusted := identity.server.Client().Transport
	previous := http.DefaultTransport
	http.DefaultTransport = trusted

	s.T().Cleanup(func() { http.DefaultTransport = previous })

	var listenConfig net.ListenConfig

	listener, err := listenConfig.Listen(s.T().Context(), "tcp", "127.0.0.1:0")
	s.Require().NoError(err)

	origin := "https://localhost:" + strings.Split(listener.Addr().String(), ":")[1]

	var handler http.Handler

	keys := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Host = strings.TrimPrefix(origin, "https://")
		handler.ServeHTTP(w, r)
	}))
	keyListener, err := listenConfig.Listen(s.T().Context(), "tcp", "0.0.0.0:0")
	s.Require().NoError(err)
	s.Require().NoError(keys.Listener.Close())
	keys.Listener = keyListener
	keys.Start()
	s.T().Cleanup(keys.Close)

	_, keyPort, err := net.SplitHostPort(keyListener.Addr().String())
	s.Require().NoError(err)

	webImage := os.Getenv("LOGSEQ_WEB_IMAGE")
	s.Require().NotEmpty(webImage, "set LOGSEQ_WEB_IMAGE to the patched web image")
	webURL := s.container(webImage, "8080", nil)
	syncURL := s.container(
		"ghcr.io/zuzuka28/logseq-selfhost-sync@sha256:"+
			"f3ec16a53e6cc70b2552318808c16be6d1e1a41d6564de2b4c801e5ccf785aae",
		"8787",
		[]string{
			"--tmpfs", "/app/data:uid=65532,gid=65532,mode=0700",
			"--add-host", "host.docker.internal:host-gateway",
			"-e", "COGNITO_ISSUER=" + origin + "/selfhost/",
			"-e", "COGNITO_CLIENT_ID=browser",
			"-e", "COGNITO_JWKS_URL=http://host.docker.internal:" + keyPort + "/selfhost/jwks",
		},
	)
	runtime, err := provider.InitGateway(s.T().Context(), config.Config{
		PublicURL: origin, TenantID: "browser", UserID: alice,
		SessionSecret: base64.StdEncoding.EncodeToString([]byte(strings.Repeat("a", 32))),
		DataDirectory: s.T().TempDir(), WebURL: webURL, SyncURL: syncURL,
		OIDC: config.OIDC{Issuer: identity.server.URL, ClientID: "logseq-test", ClientSecret: "test-secret"},
	}, slog.New(slog.DiscardHandler))
	s.Require().NoError(err)

	s.T().Cleanup(func() { s.NoError(runtime.Close()) })

	handler = &browserTransport{
		handler: runtime.Handler, mutex: sync.RWMutex{}, unavailable: make(map[string]bool),
	}
	server := httptest.NewUnstartedServer(handler)
	s.Require().NoError(server.Listener.Close())
	server.Listener = listener
	server.StartTLS()
	s.T().Cleanup(server.Close)

	// Act / Assert: the browser creates, switches, logs out, and restores from the server.
	ctx, cancel := context.WithTimeout(s.T().Context(), 5*time.Minute)
	defer cancel()

	command := exec.CommandContext(ctx, "node", "../../../web/tests/browser.ts")

	command.Env = append(os.Environ(), "LOGSEQ_TEST_ORIGIN="+origin)
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	err = command.Run()
	s.Require().NoError(err)
}

func (s *browserSuite) container(image, port string, options []string) string {
	s.T().Helper()

	name := "logseq-browser-" + uuid.NewString()
	args := make([]string, 0, 11+len(options))
	args = append(args, "run", "--rm", "-d", "--name", name, "--read-only",
		"--tmpfs", "/tmp:uid=101,gid=101,mode=1777", "-p", "127.0.0.1::"+port)
	args = append(args, options...)
	args = append(args, image)

	ctx, cancel := context.WithTimeout(s.T().Context(), time.Minute)
	defer cancel()

	output, err := exec.CommandContext(ctx, "docker", args...).CombinedOutput()
	s.Require().NoError(err, string(output))
	s.T().Cleanup(func() {
		cleanup, stop := context.WithTimeout(context.WithoutCancel(s.T().Context()), 15*time.Second)
		defer stop()

		_ = exec.CommandContext(cleanup, "docker", "rm", "-f", name).Run()
	})

	mapping, err := exec.CommandContext(ctx, "docker", "port", name, port+"/tcp").Output()
	s.Require().NoError(err)

	base := "http://" + strings.TrimSpace(string(mapping))
	client := &http.Client{Timeout: time.Second}
	s.Require().Eventually(func() bool {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, base+"/health", nil)

		response, requestErr := client.Do(req)
		if requestErr != nil {
			return false
		}
		defer response.Body.Close()

		_, _ = io.Copy(io.Discard, response.Body)

		return response.StatusCode == http.StatusOK
	}, 20*time.Second, 100*time.Millisecond)

	return base
}
