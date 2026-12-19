package identity_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
)

func TestPolicy_AuthorizeRequiresTheVerifiedTenantOwner(t *testing.T) {
	t.Parallel()

	const alice = "00000000-0000-4000-8000-000000000001"

	tests := []struct {
		name     string
		identity modelidentity.Identity
		denied   bool
	}{
		{"owner", modelidentity.Identity{Subject: "alice", UserID: alice}, false},
		{
			"same email grants no access",
			modelidentity.Identity{
				Subject: "bob", UserID: "00000000-0000-4000-8000-000000000002", Email: "alice@example.com",
			},
			true,
		},
		{"missing verified subject", modelidentity.Identity{UserID: alice}, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			policy := modelidentity.Policy{UserID: alice}
			// Act
			err := policy.Authorize(test.identity)
			// Assert
			if test.denied {
				require.ErrorIs(t, err, modelidentity.ErrDenied)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
