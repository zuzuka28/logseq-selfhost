package web

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"strings"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/gen"
	modelasset "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/pluginasset"
)

type pluginBase struct {
	URL     string `json:"url"`
	Version string `json:"version"`
}

// PluginAssetFetch serves an authenticated resource or a same-origin SDK entry wrapper.
func (h *Handler) PluginAssetFetch(
	ctx context.Context,
	request gen.PluginAssetFetchRequestObject,
) (gen.PluginAssetFetchResponseObject, error) {
	encoded, err := base64.RawURLEncoding.DecodeString(request.Base)
	if err != nil {
		return nil, modelasset.ErrInvalid
	}

	var base pluginBase

	err = json.Unmarshal(encoded, &base)
	if err != nil {
		return nil, modelasset.ErrInvalid
	}

	target, err := url.Parse(base.URL)
	if err != nil {
		return nil, modelasset.ErrInvalid
	}

	wrapper := strings.HasSuffix(request.Path, ".selfhost.html")

	resource := strings.TrimSuffix(request.Path, ".selfhost.html")
	if strings.HasPrefix(resource, "/") || strings.Contains(resource, "..") ||
		strings.ContainsAny(resource, "\\\x00") {
		return nil, modelasset.ErrInvalid
	}

	target.Path = strings.TrimRight(target.Path, "/") + "/" + resource

	query, err := url.ParseQuery(requestFrom(ctx).AssetQuery)
	if err != nil {
		return nil, modelasset.ErrInvalid
	}
	// The SDK's per-load timestamp must not invalidate a versioned server cache.
	query.Del("__v__")
	target.RawQuery = query.Encode()

	result, err := h.asset.Fetch(ctx, modelasset.FetchServiceQuery{
		Grant: request.Grant, URL: target.String(), Version: base.Version,
	})
	if err != nil {
		return nil, fmt.Errorf("fetch authenticated plugin asset: %w", err)
	}

	body := string(result.Data)
	contentType := result.ContentType

	if wrapper {
		entry := "/selfhost/plugin-assets/" + request.Grant + "/" + request.Base + "/" + resource

		body = pluginEntryHTML(entry)
		contentType = "text/html; charset=utf-8"
	}

	return wireResponse{status: http.StatusOK, headers: http.Header{
		"Content-Type": {contentType}, "Access-Control-Allow-Origin": {"*"},
		"Cross-Origin-Resource-Policy": {"cross-origin"}, "X-Frame-Options": {"SAMEORIGIN"},
		"Content-Security-Policy": {"frame-ancestors 'self'"},
		"Referrer-Policy": {"no-referrer"},
	}, body: body}, nil
}

func (h *Handler) servePluginAsset(w http.ResponseWriter, r *http.Request) {
	if h.opts.Portal || r.Method != http.MethodGet {
		http.NotFound(w, r)
		return
	}

	parts := strings.SplitN(strings.TrimPrefix(r.URL.Path, "/selfhost/plugin-assets/"), "/", 3)
	if len(parts) != 3 {
		http.NotFound(w, r)
		return
	}

	ctx := context.WithValue(r.Context(), requestKey{}, requestContext{
		ID: "", PendingID: "", Session: nil, AssetQuery: r.URL.RawQuery,
	})

	response, err := h.PluginAssetFetch(ctx, gen.PluginAssetFetchRequestObject{
		Grant: parts[0], Base: parts[1], Path: parts[2],
	})
	if err != nil {
		http.Error(w, "Plugin resource unavailable", http.StatusForbidden)
		return
	}

	err = response.VisitPluginAssetFetchResponse(w)
	if err != nil {
		h.logger.WarnContext(r.Context(), "plugin resource response failed")
	}
}

func pluginEntryHTML(entry string) string {
	kind := ""
	if strings.HasSuffix(entry, ".mjs") {
		kind = ` type="module"`
	}

	return `<!doctype html><html><head><meta charset="utf-8">
<script src="/js/lsplugin.user.js"></script></head><body><div id="app"></div><script` +
		kind + ` src="` + html.EscapeString(entry) + `"></script></body></html>`
}
