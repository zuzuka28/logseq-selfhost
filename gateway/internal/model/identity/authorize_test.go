package identity_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
)

func TestPolicy_AuthorizePreservesPersonalAndGroupBoundaries(t *testing.T) {
	t.Parallel()

	const (
		alice = "00000000-0000-4000-8000-000000000001"
		bob   = "00000000-0000-4000-8000-000000000002"
	)

	tests := []struct {
		name     string
		policy   modelidentity.Policy
		identity modelidentity.Identity
		denied   bool
	}{
		{
			"personal owner",
			modelidentity.Policy{Type: "personal", UserIDs: []string{alice}},
			modelidentity.Identity{Subject: "alice", UserID: alice},
			false,
		},
		{
			"same email cannot grant personal access",
			modelidentity.Policy{Type: "personal", UserIDs: []string{alice}},
			modelidentity.Identity{Subject: "bob", UserID: bob, Email: "alice@example.com"},
			true,
		},
		{
			"shared member",
			modelidentity.Policy{Type: "shared", Groups: []string{"logseq-family"}},
			modelidentity.Identity{Subject: "bob", UserID: bob, Groups: []string{"logseq-family"}},
			false,
		},
		{
			"group name prefix is not membership",
			modelidentity.Policy{Type: "shared", Groups: []string{"logseq-family"}},
			modelidentity.Identity{
				Subject: "bob",
				UserID:  bob,
				Groups:  []string{"logseq-family-admin"},
			},
			true,
		},
		{
			"unverified identity is rejected",
			modelidentity.Policy{Type: "shared", Groups: []string{"logseq-family"}},
			modelidentity.Identity{UserID: bob, Groups: []string{"logseq-family"}},
			true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			policy := test.policy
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
