package web

import (
	"context"
	"net/http"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/gen"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/pluginasset"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/profile"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/session"
	modelsession "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/session"
)

type (
	// Dependencies contains the services consumed by the HTTP surface.
	Dependencies struct {
		Session SessionService
		Token   session.TokenRepository
		Profile ProfileService
		Asset   pluginasset.Service
	}
	// SessionService supplies authentication middleware and session operations.
	SessionService interface {
		session.Service
		Fetch(ctx context.Context, qry modelsession.FetchServiceQuery) (*modelsession.Session, error)
	}
	// ProfileService supplies synchronization and the private encryption marker.
	ProfileService interface {
		profile.Service
		session.KeyService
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
	// ProfileHandler groups the generated plugin profile synchronization operations.
	ProfileHandler interface {
		ProfilePush(
			ctx context.Context,
			request gen.ProfilePushRequestObject,
		) (gen.ProfilePushResponseObject, error)
		ProfilePull(
			ctx context.Context,
			request gen.ProfilePullRequestObject,
		) (gen.ProfilePullResponseObject, error)
		ProfileEvents(
			ctx context.Context,
			request gen.ProfileEventsRequestObject,
		) (gen.ProfileEventsResponseObject, error)
	}
	// PluginAssetHandler groups capability-scoped resource operations.
	PluginAssetHandler interface {
		http.Handler
		PluginGrant(
			ctx context.Context,
			request gen.PluginGrantRequestObject,
		) (gen.PluginGrantResponseObject, error)
		PluginAssetFetch(
			ctx context.Context,
			request gen.PluginAssetFetchRequestObject,
		) (gen.PluginAssetFetchResponseObject, error)
	}
)
