package pluginasset

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"time"

	modelasset "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/pluginasset"
)

func validateURL(raw string) (*url.URL, error) {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.Hostname() == "" ||
		parsed.User != nil || parsed.Fragment != "" {
		return nil, modelasset.ErrInvalid
	}

	return parsed, nil
}

func checkRedirect(request *http.Request, previous []*http.Request) error {
	if len(previous) >= 5 {
		return fmt.Errorf("too many resource redirects: %w", modelasset.ErrInvalid)
	}

	_, err := validateURL(request.URL.String())

	return err
}

func (r *networkPolicy) permits(ip netip.Addr) bool {
	ip = ip.Unmap()
	for _, allowed := range r.allowed {
		if allowed.Contains(ip) {
			return true
		}
	}

	return ip.IsGlobalUnicast() && !ip.IsPrivate() && !ip.IsLoopback() &&
		!ip.IsLinkLocalUnicast() && !netip.MustParsePrefix("100.64.0.0/10").Contains(ip)
}

func (r *networkPolicy) dial(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, fmt.Errorf("parse plugin endpoint: %w", err)
	}

	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return nil, fmt.Errorf("resolve plugin endpoint: %w", err)
	}

	if len(ips) == 0 {
		return nil, modelasset.ErrInvalid
	}

	for _, ip := range ips {
		if !r.permits(ip) {
			return nil, modelasset.ErrInvalid
		}
	}

	dialer := &net.Dialer{ //nolint:exhaustruct // Other socket options use OS defaults.
		Timeout: 10 * time.Second, KeepAlive: 30 * time.Second,
	}

	var connection net.Conn
	for _, ip := range ips {
		connection, err = dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
		if err == nil {
			return connection, nil
		}
	}

	return nil, fmt.Errorf("connect plugin endpoint: %w", err)
}
