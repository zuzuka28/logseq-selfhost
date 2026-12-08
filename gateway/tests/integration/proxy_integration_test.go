package integration_test

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"time"

	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
)

func (s *gatewaySuite) TestProxyStripsCallerCredentialsAndSignsActualIdentity() {
	// Arrange
	p := s.provider(alice, nil)
	g := s.gateway(p, "personal", modelidentity.Policy{Type: "personal", UserIDs: []string{alice}})
	cookie := s.login(g, p)
	req, err := http.NewRequestWithContext(
		s.T().Context(),
		http.MethodGet,
		g.server.URL+"/graphs?token=forged",
		nil,
	)
	s.Require().NoError(err)

	public, _ := url.Parse(g.origin)
	req.Host = public.Host
	req.Header.Set("Cookie", cookie)
	req.Header.Set("Authorization", "Bearer forged")
	req.Header.Set("X-Db-Sync-Admin-Token", "forged-admin")
	// Act
	response, err := g.server.Client().Do(req)
	s.Require().NoError(err)

	defer response.Body.Close()

	var upstream map[string]string
	s.Require().NoError(json.NewDecoder(response.Body).Decode(&upstream))
	// Assert
	s.Equal(http.StatusOK, response.StatusCode)
	s.Empty(upstream["admin"])
	s.Empty(upstream["cookie"])
	s.Empty(upstream["token"])
	s.NotContains(upstream["authorization"], "forged")
	s.Contains(upstream["authorization"], "Bearer ey")
}

func (s *gatewaySuite) TestLogoutClosesAnAlreadyUpgradedWebSocket() {
	// Arrange
	p := s.provider(alice, nil)
	g := s.gateway(p, "personal", modelidentity.Policy{Type: "personal", UserIDs: []string{alice}})
	cookie := s.login(g, p)
	address, err := url.Parse(g.server.URL)
	s.Require().NoError(err)
	connection, err := (&net.Dialer{Timeout: 5 * time.Second}).DialContext(
		s.T().Context(),
		"tcp",
		address.Host,
	)
	s.Require().NoError(err)
	s.T().Cleanup(func() { _ = connection.Close() })
	s.Require().NoError(connection.SetDeadline(time.Now().Add(5 * time.Second)))

	public, _ := url.Parse(g.origin)
	_, err = fmt.Fprintf(
		connection,
		"GET /sync/graph-id HTTP/1.1\r\nHost: %s\r\nOrigin: %s\r\nCookie: %s\r\n"+
			"Connection: Upgrade\r\nUpgrade: websocket\r\nSec-WebSocket-Version: 13\r\n"+
			"Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\n\r\n",
		public.Host,
		g.origin,
		cookie,
	)
	s.Require().NoError(err)

	reader := bufio.NewReader(connection)
	upgrade, err := http.ReadResponse(reader, nil)
	s.Require().NoError(err)

	defer upgrade.Body.Close()

	s.Require().Equal(http.StatusSwitchingProtocols, upgrade.StatusCode)
	// Act
	logout := s.request(g, http.MethodPost, "/selfhost/logout", cookie, g.origin)
	_, readErr := reader.ReadByte()
	// Assert
	s.Equal(http.StatusOK, logout.StatusCode)
	s.Require().Error(readErr)

	if networkErr, ok := errors.AsType[net.Error](readErr); ok {
		s.False(networkErr.Timeout())
	}
}
