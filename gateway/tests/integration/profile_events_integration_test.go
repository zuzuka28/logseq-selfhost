package integration_test

import (
	"bufio"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"time"

	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
)

func (s *gatewaySuite) TestProfileEventsCloseWhenSessionIsRevoked() {
	// Arrange
	p := s.provider(alice)
	g := s.gateway(p, "alice", modelidentity.Policy{UserID: alice})
	cookie := s.login(g, p)
	address, err := url.Parse(g.server.URL)
	s.Require().NoError(err)
	connection, err := (&net.Dialer{Timeout: 5 * time.Second}).DialContext(
		s.T().Context(), "tcp", address.Host,
	)
	s.Require().NoError(err)
	s.T().Cleanup(func() { _ = connection.Close() })
	s.Require().NoError(connection.SetDeadline(time.Now().Add(5 * time.Second)))

	public, err := url.Parse(g.origin)
	s.Require().NoError(err)
	_, err = fmt.Fprintf(connection,
		"GET /selfhost/profile-sync/events HTTP/1.1\r\n"+
			"Host: %s\r\nOrigin: %s\r\nCookie: %s\r\n"+
			"Connection: Upgrade\r\nUpgrade: websocket\r\nSec-WebSocket-Version: 13\r\n"+
			"Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\n\r\n", public.Host, g.origin, cookie)
	s.Require().NoError(err)

	reader := bufio.NewReader(connection)
	upgrade, err := http.ReadResponse(reader, nil)
	s.Require().NoError(err)

	defer upgrade.Body.Close()

	s.Require().Equal(http.StatusSwitchingProtocols, upgrade.StatusCode)
	// Act
	logout := s.request(g, http.MethodPost, "/selfhost/logout", cookie, g.origin)
	_, err = reader.ReadByte()
	// Assert
	s.Equal(http.StatusOK, logout.StatusCode)
	s.Require().Error(err)
}
