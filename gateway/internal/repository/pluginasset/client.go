package pluginasset

import (
	"crypto/tls"
	"crypto/x509"
	"net/http"
	"net/netip"
	"time"
)

// NetworkOpts defines trust roots and explicitly permitted private development networks.
type NetworkOpts struct {
	Roots           *x509.CertPool
	AllowedNetworks []netip.Prefix
}

type networkPolicy struct{ allowed []netip.Prefix }

// NewClient creates the restricted resource client used by the composition root.
func NewClient(opts NetworkOpts) *http.Client {
	policy := &networkPolicy{allowed: opts.AllowedNetworks}
	transport := &http.Transport{ //nolint:exhaustruct // Other fields use safe defaults.
		DialContext: policy.dial,
		TLSClientConfig: &tls.Config{ //nolint:exhaustruct // Other TLS options use safe defaults.
			RootCAs: opts.Roots, MinVersion: tls.VersionTLS12,
		},
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 20 * time.Second,
		IdleConnTimeout:       60 * time.Second,
	}

	return &http.Client{ //nolint:exhaustruct // No cookies or ambient proxy.
		Timeout: 30 * time.Second, Transport: transport, CheckRedirect: checkRedirect,
	}
}
