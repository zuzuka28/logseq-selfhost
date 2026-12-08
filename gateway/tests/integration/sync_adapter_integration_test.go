//go:build sync_integration

package integration_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"time"

	"github.com/google/uuid"
	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
	modelsession "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/session"
)

func (s *gatewaySuite) TestStandardSyncAdapterAcceptsBridgeAndPreservesGraphACL() {
	// Arrange
	p := s.provider(alice, nil)
	g := s.gateway(p, "personal", modelidentity.Policy{Type: "personal", UserIDs: []string{alice}})
	cookie := s.login(g, p)
	response := s.request(g, http.MethodGet, "/selfhost/session", cookie, "")

	var credentials struct {
		IDToken string `json:"id_token"`
	}
	s.Require().NoError(json.NewDecoder(response.Body).Decode(&credentials))

	keys := httptest.NewUnstartedServer(
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_ = json.NewEncoder(w).Encode(g.signer.Keys())
		}),
	)

	var listenConfig net.ListenConfig

	listener, err := listenConfig.Listen(s.T().Context(), "tcp", "0.0.0.0:0")
	s.Require().NoError(err)
	s.Require().NoError(keys.Listener.Close())
	keys.Listener = listener
	keys.Start()
	s.T().Cleanup(keys.Close)

	_, port, err := net.SplitHostPort(listener.Addr().String())
	s.Require().NoError(err)

	name := "logseq-sync-test-" + uuid.NewString()
	image := "ghcr.io/zuzuka28/logseq-selfhost-sync@sha256:" +
		"f3ec16a53e6cc70b2552318808c16be6d1e1a41d6564de2b4c801e5ccf785aae"

	ctx, cancel := context.WithTimeout(s.T().Context(), 3*time.Minute)
	defer cancel()

	command := exec.CommandContext(
		ctx,
		"docker",
		"run",
		"--rm",
		"-d",
		"--name",
		name,
		"-p",
		"127.0.0.1::8787",
		"--read-only",
		"--tmpfs",
		"/app/data:uid=65532,gid=65532,mode=0700",
		"--add-host",
		"host.docker.internal:host-gateway",
		"-e",
		"COGNITO_ISSUER="+g.origin+"/selfhost/",
		"-e",
		"COGNITO_CLIENT_ID=personal",
		"-e",
		fmt.Sprintf("COGNITO_JWKS_URL=http://host.docker.internal:%s/selfhost/jwks", port),
		image,
	)
	output, err := command.CombinedOutput()
	s.Require().NoError(err, string(output))
	s.T().Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(
			context.WithoutCancel(s.T().Context()),
			10*time.Second,
		)
		defer cleanupCancel()

		_ = exec.CommandContext(cleanupCtx, "docker", "rm", "-f", name).Run()
	})

	mapping, err := exec.CommandContext(ctx, "docker", "port", name, "8787/tcp").Output()
	s.Require().NoError(err)

	base := "http://" + strings.TrimSpace(string(mapping))
	client := &http.Client{Timeout: 3 * time.Second}
	s.Require().Eventually(func() bool {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, base+"/health", nil)

		health, requestErr := client.Do(req)
		if requestErr != nil {
			return false
		}
		defer health.Body.Close()

		return health.StatusCode == http.StatusOK
	}, 10*time.Second, 50*time.Millisecond)
	// Act
	created := s.syncRequest(client, base, http.MethodPost, "/graphs", credentials.IDToken,
		`{"graph-name":"test-graph","graph-e2ee?":false,"graph-ready-for-use?":true}`)

	var graph struct {
		ID string `json:"graph-id"`
	}
	s.Require().NoError(json.NewDecoder(created.Body).Decode(&graph))
	// Assert
	s.Require().Equal(http.StatusOK, created.StatusCode)
	s.Require().NotEmpty(graph.ID)
	s.assertAdditionalNamedGraphs(client, base, credentials.IDToken)
	// Arrange
	bobToken, err := g.signer.Sign(
		s.T().Context(),
		modelsession.SignRepositoryQuery{Session: modelsession.Session{
			Identity: modelidentity.Identity{Subject: "bob", UserID: bob, Username: "bob"}}},
	)
	s.Require().NoError(err)
	// Act
	denied := s.syncRequest(
		client,
		base,
		http.MethodGet,
		"/graphs/"+graph.ID+"/access",
		bobToken,
		"",
	)
	anonymous := s.syncRequest(client, base, http.MethodGet, "/graphs", "", "")
	// Assert
	s.Equal(http.StatusForbidden, denied.StatusCode)
	s.Equal(http.StatusUnauthorized, anonymous.StatusCode)
	// Arrange
	member := s.syncRequest(
		client,
		base,
		http.MethodPost,
		"/graphs/"+graph.ID+"/members",
		credentials.IDToken,
		`{"user-id":"`+bob+`","role":"member"}`,
	)
	s.Require().Equal(http.StatusOK, member.StatusCode)
	// Act
	allowed := s.syncRequest(
		client,
		base,
		http.MethodGet,
		"/graphs/"+graph.ID+"/access",
		bobToken,
		"",
	)
	// Assert
	s.Equal(http.StatusOK, allowed.StatusCode)
}

func (s *gatewaySuite) syncRequest(
	client *http.Client,
	base, method, path, token, body string,
) *http.Response {
	s.T().Helper()

	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}

	req, err := http.NewRequestWithContext(s.T().Context(), method, base+path, reader)
	s.Require().NoError(err)
	req.Header.Set("Content-Type", "application/json")

	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	response, err := client.Do(req)
	s.Require().NoError(err)
	s.T().Cleanup(func() { _ = response.Body.Close() })

	return response
}

func (s *gatewaySuite) assertAdditionalNamedGraphs(client *http.Client, base, token string) {
	s.T().Helper()
	// Act: a single account can create independently named graphs without a graph-count setting.
	for _, name := range []string{"Work", "Личные заметки"} {
		payload, marshalErr := json.Marshal(map[string]any{
			"graph-name": name, "graph-e2ee?": false, "graph-ready-for-use?": true,
		})
		s.Require().NoError(marshalErr)
		additional := s.syncRequest(client, base, http.MethodPost, "/graphs", token,
			string(payload))
		s.Require().Equal(http.StatusOK, additional.StatusCode)
	}

	listed := s.syncRequest(client, base, http.MethodGet, "/graphs", token, "")

	type namedGraph struct {
		ID string `json:"graph-id"`
		Name string `json:"graph-name"`
	}

	var listing struct {
		Graphs []namedGraph `json:"graphs"`
	}
	s.Require().NoError(json.NewDecoder(listed.Body).Decode(&listing))
	graphs := listing.Graphs
	s.Require().Len(graphs, 3)
	names := make([]string, 0, len(graphs))
	ids := make(map[string]bool)

	for _, item := range graphs {
		names = append(names, item.Name)
		ids[item.ID] = true
	}

	s.ElementsMatch([]string{"test-graph", "Work", "Личные заметки"}, names)
	s.Len(ids, 3)
}
