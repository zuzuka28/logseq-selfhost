package config_test

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/config"
)

func TestPortalConfigurationRequiresNamedTenantSubdomains(t *testing.T) {
	t.Parallel()

	for _, target := range []struct {
		name  string
		url   string
		valid bool
	}{
		{name: "tenant subdomain", url: "https://alice.notes.example.com", valid: true},
		{name: "other tenant name", url: "https://bob.notes.example.com"},
		{name: "foreign host", url: "https://alice.foreign.example.com"},
		{name: "insecure scheme", url: "http://alice.notes.example.com"},
		{name: "path prefix", url: "https://alice.notes.example.com/graphs"},
	} {
		t.Run(target.name, func(t *testing.T) {
			t.Parallel()
			cfg := config.Config{
				ListenAddress: ":3000", PublicURL: "https://notes.example.com",
				TenantID: "portal", TenantType: "shared", AllowedGroups: []string{"access-logseq"},
				OIDC:          config.OIDC{ClientID: "test", ClientSecret: "test"},
				SessionSecret: base64.StdEncoding.EncodeToString([]byte(strings.Repeat("a", 32))),
				DataDirectory: t.TempDir(),
				Spaces: []config.Space{{ID: "alice", Name: "Personal", URL: target.url,
					TenantType:     "personal",
					AllowedUserIDs: []string{"00000000-0000-4000-8000-000000000001"}}},
			}

			err := cfg.Validate()
			if target.valid {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
		})
	}
}
