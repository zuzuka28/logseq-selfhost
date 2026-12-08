package web

import (
	"net/http"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/request"
	modelsession "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/session"
)

func (h *Handler) public(next http.Handler) http.Handler {
	return h.withValidation(withRequestMetadata(next))
}

func (h *Handler) private(next http.Handler) http.Handler {
	return h.public(h.withSession(next))
}

func withHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		setHeaders(w)
		next.ServeHTTP(w, r)
	})
}

func (h *Handler) withValidation(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		err := h.validateRequest(r)
		if err != nil {
			h.respondRequestError(w, r, err)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func withRequestMetadata(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := request.With(r.Context(), request.Metadata{
			ID: cookieValue(r, request.SessionCookie), PendingID: cookieValue(r, request.LoginCookie),
			Session: nil, AssetQuery: r.URL.RawQuery, Request: r,
		})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (h *Handler) withSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		metadata := request.From(r.Context())

		current, err := h.session.Fetch(r.Context(), modelsession.FetchServiceQuery{ID: metadata.ID})
		if err != nil {
			h.denyRequest(w, r, err)
			return
		}

		metadata.Session = current
		next.ServeHTTP(w, r.WithContext(request.With(r.Context(), metadata)))
	})
}

func (h *Handler) withTrackedUpgrade(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		metadata := request.From(r.Context())
		next.ServeHTTP(h.trackUpgrade(w, r, metadata.ID), r)
	})
}

func withBodyLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1024*1024+1)
		next.ServeHTTP(w, r)
	})
}
