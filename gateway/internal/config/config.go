// Package config defines the gateway's deployment configuration.
package config

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"regexp"

	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
)

type (
	// Config defines one isolated tenant process.
	Config struct {
		ListenAddress  string   `yaml:"listenAddress"`
		PublicURL      string   `yaml:"publicUrl"`
		TenantID       string   `yaml:"tenantId"`
		TenantType     string   `yaml:"tenantType"`
		AllowedUserIDs []string `yaml:"allowedUserIds"`
		AllowedGroups  []string `yaml:"allowedGroups"`
		OIDC           OIDC     `yaml:"oidc"`
		SessionSecret  string   `yaml:"sessionSecret"`
		DataDirectory  string   `yaml:"dataDirectory"`
		WebURL         string   `yaml:"webUrl"`
		SyncURL        string   `yaml:"syncUrl"`
	}
	// OIDC is a confidential Authentik provider configuration.
	OIDC struct {
		Issuer       string `yaml:"issuer"`
		ClientID     string `yaml:"clientId"`
		ClientSecret string `yaml:"clientSecret"`
	}
)

// Validate requires an HTTPS origin, loopback backends and explicit access policy.
func (c Config) Validate() error {
	err := validateOrigin(c.PublicURL)
	if err != nil {
		return fmt.Errorf("public URL: %w", err)
	}

	err = c.validateIdentity()
	if err != nil {
		return fmt.Errorf("tenant identity: %w", err)
	}

	err = c.validateSecrets()
	if err != nil {
		return fmt.Errorf("required configuration: %w", err)
	}

	for _, value := range []string{c.WebURL, c.SyncURL} {
		err = validateBackend(value)
		if err != nil {
			return fmt.Errorf("backend URL: %w", err)
		}
	}

	return nil
}

func (c Config) validateIdentity() error {
	if !regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`).MatchString(c.TenantID) {
		return fmt.Errorf("tenant ID: %w", errInvalid)
	}

	policy := modelidentity.Policy{
		Type:    c.TenantType,
		UserIDs: c.AllowedUserIDs,
		Groups:  c.AllowedGroups,
	}

	err := policy.Validate()
	if err != nil {
		return fmt.Errorf("validate tenant policy: %w", err)
	}

	return nil
}

func (c Config) validateSecrets() error {
	key, err := base64.StdEncoding.DecodeString(c.SessionSecret)
	if err != nil || len(key) != 32 {
		return fmt.Errorf("session key: %w", errInvalid)
	}

	if c.ListenAddress == "" || c.DataDirectory == "" || c.OIDC.ClientID == "" ||
		c.OIDC.ClientSecret == "" {
		return fmt.Errorf("missing required value: %w", errInvalid)
	}

	return nil
}

func validateBackend(value string) error {
	u, err := url.Parse(value)
	if err != nil {
		return fmt.Errorf("parse backend: %w", err)
	}

	if u.Scheme != "http" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return errInvalid
	}

	if u.Path != "" && u.Path != "/" {
		return errInvalid
	}

	if u.Hostname() != "127.0.0.1" && u.Hostname() != "localhost" {
		return errInvalid
	}

	return nil
}

func validateOrigin(value string) error {
	u, err := url.Parse(value)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.RawQuery != "" ||
		u.Fragment != "" || (u.Path != "" && u.Path != "/") {
		return errInvalid
	}

	return nil
}
