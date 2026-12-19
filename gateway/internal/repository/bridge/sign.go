package bridge

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	modelsession "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/session"
)

// Sign preserves individual user identity and binds credentials to one tenant.
func (r *Repository) Sign(
	ctx context.Context,
	qry modelsession.SignRepositoryQuery,
) (string, error) {
	err := ctx.Err()
	if err != nil {
		return "", fmt.Errorf("sign context: %w", err)
	}

	actor := qry.Session.Identity
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"iss": r.issuer, "aud": r.tenantID, "sub": actor.UserID, "iat": r.clock().Unix(),
		"exp": r.clock().Add(5 * time.Minute).Unix(), "token_use": "id", "tenant_id": r.tenantID,
		"email": actor.Email, "email_verified": actor.EmailVerified,
		"cognito:username": actor.Username, "cognito:groups": []string{"rtc_2025_07_10"},
	})
	token.Header["kid"] = r.tenantID

	signed, err := token.SignedString(r.key)
	if err != nil {
		return "", fmt.Errorf("sign bridge credential: %w", err)
	}

	return signed, nil
}
