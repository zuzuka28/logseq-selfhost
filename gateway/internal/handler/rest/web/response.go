package web

import (
	"fmt"
	"html"
	"io"
	"net/http"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/gen"
)

const (
	sessionCookie = "__Host-logseq"
	loginCookie   = "__Host-logseq-login"
)

type wireResponse struct {
	status  int
	headers http.Header
	body    string
}

func htmlResponse(title, body string) wireResponse {
	const (
		policy = "default-src 'none'; style-src 'unsafe-inline'; form-action 'self'; frame-ancestors 'none'"
		head   = `<!doctype html><html lang="ru"><meta charset="utf-8">
<meta name="viewport" content="width=device-width"><title>`
		style = `</title><style>
body{font:18px system-ui;max-width:48rem;margin:10vh auto;padding:2rem;color:#222}
p{line-height:1.6}a,button{font:inherit}</style><h1>`
	)

	return wireResponse{
		status: http.StatusOK,
		headers: http.Header{
			"Content-Type":            {"text/html; charset=utf-8"},
			"Content-Security-Policy": {policy},
		},
		body: head + html.EscapeString(
			title,
		) + style + html.EscapeString(
			title,
		) + "</h1>" + body + "</html>",
	}
}

func browserCookie(name, value string, maxAge int) string {
	cookie := &http.Cookie{ //nolint:exhaustruct // Optional attributes use secure defaults.
		Name:     name,
		Value:    value,
		Path:     "/",
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   maxAge,
	}

	return cookie.String()
}

func (r wireResponse) VisitLoginBeginResponse(w http.ResponseWriter) error     { return r.write(w) }
func (r wireResponse) VisitLoginExchangeResponse(w http.ResponseWriter) error  { return r.write(w) }
func (r wireResponse) VisitSessionAccountResponse(w http.ResponseWriter) error { return r.write(w) }
func (r wireResponse) VisitSpaceSearchResponse(w http.ResponseWriter) error    { return r.write(w) }
func (r wireResponse) VisitSessionLogoutPromptResponse(w http.ResponseWriter) error {
	return r.write(w)
}
func (r wireResponse) VisitSessionDeleteResponse(w http.ResponseWriter) error { return r.write(w) }

var (
	_ gen.LoginBeginResponseObject          = (*wireResponse)(nil)
	_ gen.LoginExchangeResponseObject       = (*wireResponse)(nil)
	_ gen.SessionAccountResponseObject      = (*wireResponse)(nil)
	_ gen.SpaceSearchResponseObject         = (*wireResponse)(nil)
	_ gen.SessionLogoutPromptResponseObject = (*wireResponse)(nil)
	_ gen.SessionDeleteResponseObject       = (*wireResponse)(nil)
)

func (r wireResponse) VisitPluginAssetFetchResponse(w http.ResponseWriter) error { return r.write(w) }

func (r wireResponse) write(w http.ResponseWriter) error {
	for key, values := range r.headers {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}

	w.WriteHeader(r.status)

	_, err := io.WriteString(w, r.body)
	if err != nil {
		return fmt.Errorf("write response: %w", err)
	}

	return nil
}
