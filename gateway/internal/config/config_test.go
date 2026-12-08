package config_test

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/config"
)

func TestTenantConfigurationRequiresOneImmutableOwner(t *testing.T) {
	t.Parallel()

	for _, owner := range []struct {
		name  string
		id    string
		valid bool
	}{
		{"owner UUID", "00000000-0000-4000-8000-000000000001", true},
		{"missing owner", "", false},
		{"group name", "logseq-users", false},
		{"nil UUID", "00000000-0000-0000-0000-000000000000", false},
	} {
		t.Run(owner.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			cfg := config.Config{
				ListenAddress: ":3000", PublicURL: "https://alice.notes.example.com",
				TenantID: "alice", UserID: owner.id,
				OIDC:          config.OIDC{ClientID: "test", ClientSecret: "test"},
				SessionSecret: base64.StdEncoding.EncodeToString([]byte(strings.Repeat("a", 32))),
				DataDirectory: t.TempDir(), WebURL: "http://127.0.0.1:8080", SyncURL: "http://127.0.0.1:8787",
			}
			// Act
			err := cfg.Validate()
			// Assert
			if owner.valid {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
		})
	}
}
