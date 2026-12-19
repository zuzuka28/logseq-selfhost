package web

import (
	"context"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/gen"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/session"
	modelsession "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/session"
)

type (
	// Dependencies contains the services consumed by the HTTP surface.
	Dependencies struct {
		Session SessionService
		Token   session.TokenRepository
	}
	// SessionService supplies authentication middleware and session operations.
	SessionService interface {
		session.Service
		Fetch(ctx context.Context, qry modelsession.FetchServiceQuery) (*modelsession.Session, error)
	}
	// SessionHandler groups the generated browser authentication operations.
	SessionHandler interface {
		LoginBegin(
			ctx context.Context,
			request gen.LoginBeginRequestObject,
		) (gen.LoginBeginResponseObject, error)
		LoginExchange(
			ctx context.Context,
			request gen.LoginExchangeRequestObject,
		) (gen.LoginExchangeResponseObject, error)
		BridgeKeys(
			ctx context.Context,
			request gen.BridgeKeysRequestObject,
		) (gen.BridgeKeysResponseObject, error)
		SessionFetch(
			ctx context.Context,
			request gen.SessionFetchRequestObject,
		) (gen.SessionFetchResponseObject, error)
		SessionRefresh(
			ctx context.Context,
			request gen.SessionRefreshRequestObject,
		) (gen.SessionRefreshResponseObject, error)
		SessionUserInfo(
			ctx context.Context,
			request gen.SessionUserInfoRequestObject,
		) (gen.SessionUserInfoResponseObject, error)
		SessionAccount(
			ctx context.Context,
			request gen.SessionAccountRequestObject,
		) (gen.SessionAccountResponseObject, error)
		SessionLogoutPrompt(
			ctx context.Context,
			request gen.SessionLogoutPromptRequestObject,
		) (gen.SessionLogoutPromptResponseObject, error)
		SessionDelete(
			ctx context.Context,
			request gen.SessionDeleteRequestObject,
		) (gen.SessionDeleteResponseObject, error)
	}
)
