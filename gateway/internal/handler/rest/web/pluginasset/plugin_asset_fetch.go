package pluginasset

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
	httprequest "github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/request"
	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/response"
	modelasset "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/pluginasset"
)

type (
	pluginBase struct {
		URL     string `json:"url"`
		Version string `json:"version"`
	}
	pluginResource struct {
		query   modelasset.FetchServiceQuery
		wrapper bool
		entry   string
	}
)

// PluginAssetFetch prepares the resource query, fetches bytes and builds the response.
func (h *Handler) PluginAssetFetch(
	ctx context.Context,
	request gen.PluginAssetFetchRequestObject,
) (gen.PluginAssetFetchResponseObject, error) {
	resource, err := preparePluginResource(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("prepare plugin resource: %w", err)
	}

	result, err := h.asset.Fetch(ctx, resource.query)
	if err != nil {
		return nil, fmt.Errorf("fetch authenticated plugin asset: %w", err)
	}

	return preparePluginAssetResponse(resource, result), nil
}

func preparePluginResource(
	ctx context.Context,
	request gen.PluginAssetFetchRequestObject,
) (pluginResource, error) {
	resource := pluginResource{
		query:   modelasset.FetchServiceQuery{Grant: request.Grant, URL: "", Version: ""},
		wrapper: strings.HasSuffix(request.Path, ".selfhost.html"), entry: "",
	}

	base, err := decodePluginBase(request.Base)
	if err != nil {
		return resource, err
	}

	path := strings.TrimSuffix(request.Path, ".selfhost.html")

	target, err := preparePluginTarget(base.URL, path, httprequest.From(ctx).AssetQuery)
	if err != nil {
		return resource, err
	}

	resource.query.URL = target
	resource.query.Version = base.Version
	resource.entry = "/selfhost/plugin-assets/" + request.Grant + "/" + request.Base + "/" + path

	return resource, nil
}

func decodePluginBase(value string) (pluginBase, error) {
	base := pluginBase{URL: "", Version: ""}

	encoded, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return base, modelasset.ErrInvalid
	}

	err = json.Unmarshal(encoded, &base)
	if err != nil {
		return base, modelasset.ErrInvalid
	}

	return base, nil
}

func preparePluginTarget(base, path, rawQuery string) (string, error) {
	if strings.HasPrefix(path, "/") || strings.Contains(path, "..") || strings.ContainsAny(path, "\\\x00") {
		return "", modelasset.ErrInvalid
	}

	target, err := url.Parse(base)
	if err != nil {
		return "", modelasset.ErrInvalid
	}

	query, err := url.ParseQuery(rawQuery)
	if err != nil {
		return "", modelasset.ErrInvalid
	}

	// The SDK's per-load timestamp must not invalidate a versioned server cache.
	query.Del("__v__")

	target.Path = strings.TrimRight(target.Path, "/") + "/" + path
	target.RawQuery = query.Encode()

	return target.String(), nil
}

func preparePluginAssetResponse(resource pluginResource, asset *modelasset.Asset) response.Response {
	body := string(asset.Data)
	contentType := asset.ContentType

	if resource.wrapper {
		body = pluginEntryHTML(resource.entry)
		contentType = "text/html; charset=utf-8"
	}

	return response.Response{Status: http.StatusOK, Headers: http.Header{
		"Content-Type": {contentType}, "Access-Control-Allow-Origin": {"*"},
		"Cross-Origin-Resource-Policy": {"cross-origin"}, "X-Frame-Options": {"SAMEORIGIN"},
		"Content-Security-Policy": {"frame-ancestors 'self'"}, "Referrer-Policy": {"no-referrer"},
	}, Body: body}
}

// ServeHTTP parses nested plugin resource paths before invoking the generated operation.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	request, err := preparePluginAssetRequest(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	ctx := preparePluginAssetContext(r.Context(), r)

	result, err := h.PluginAssetFetch(ctx, request)
	if err != nil {
		http.Error(w, "Plugin resource unavailable", http.StatusForbidden)
		return
	}

	err = result.VisitPluginAssetFetchResponse(w)
	if err != nil {
		h.logger.WarnContext(ctx, "plugin resource response failed")
	}
}

func preparePluginAssetRequest(r *http.Request) (gen.PluginAssetFetchRequestObject, error) {
	empty := gen.PluginAssetFetchRequestObject{Grant: "", Base: "", Path: ""}
	if r.Method != http.MethodGet {
		return empty, modelasset.ErrInvalid
	}

	parts := strings.SplitN(strings.TrimPrefix(r.URL.Path, "/selfhost/plugin-assets/"), "/", 3)
	if len(parts) != 3 {
		return empty, modelasset.ErrInvalid
	}

	return gen.PluginAssetFetchRequestObject{Grant: parts[0], Base: parts[1], Path: parts[2]}, nil
}

func preparePluginAssetContext(ctx context.Context, r *http.Request) context.Context {
	return httprequest.With(ctx, httprequest.Metadata{
		ID: "", PendingID: "", Session: nil, AssetQuery: r.URL.RawQuery, Request: r,
	})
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
