// Package response defines response visitors shared within the web surface.
package response

import (
	"fmt"
	"html"
	"io"
	"net/http"

	"github.com/zuzuka28/logseq-selfhost/gateway/internal/handler/rest/web/gen"
)

// Response carries an explicitly rendered response with transport headers.
type Response struct {
	Status  int
	Headers http.Header
	Body    string
}

// HTML renders the common browser page shell.
func HTML(title, body string) Response {
	const (
		policy = "default-src 'none'; style-src 'unsafe-inline'; form-action 'self'; frame-ancestors 'none'"
		head   = `<!doctype html><html lang="en"><meta charset="utf-8">
<meta name="viewport" content="width=device-width"><title>`
		style = `</title><style>
body{font:18px system-ui;max-width:48rem;margin:10vh auto;padding:2rem;color:#222}
p{line-height:1.6}a,button{font:inherit}</style><h1>`
	)

	return Response{
		Status: http.StatusOK,
		Headers: http.Header{
			"Content-Type":            {"text/html; charset=utf-8"},
			"Content-Security-Policy": {policy},
		},
		Body: head + html.EscapeString(
			title,
		) + style + html.EscapeString(
			title,
		) + "</h1>" + body + "</html>",
	}
}

func (r Response) VisitLoginBeginResponse(w http.ResponseWriter) error     { return r.Write(w) }
func (r Response) VisitLoginExchangeResponse(w http.ResponseWriter) error  { return r.Write(w) }
func (r Response) VisitSessionAccountResponse(w http.ResponseWriter) error { return r.Write(w) }
func (r Response) VisitSessionLogoutPromptResponse(w http.ResponseWriter) error {
	return r.Write(w)
}
func (r Response) VisitSessionDeleteResponse(w http.ResponseWriter) error { return r.Write(w) }

var (
	_ gen.LoginBeginResponseObject          = (*Response)(nil)
	_ gen.LoginExchangeResponseObject       = (*Response)(nil)
	_ gen.SessionAccountResponseObject      = (*Response)(nil)
	_ gen.SessionLogoutPromptResponseObject = (*Response)(nil)
	_ gen.SessionDeleteResponseObject       = (*Response)(nil)
)

func (r Response) VisitPluginAssetFetchResponse(w http.ResponseWriter) error { return r.Write(w) }

// Write sends headers, status and response body.
func (r Response) Write(w http.ResponseWriter) error {
	for key, values := range r.Headers {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}

	w.WriteHeader(r.Status)

	_, err := io.WriteString(w, r.Body)
	if err != nil {
		return fmt.Errorf("write response: %w", err)
	}

	return nil
}
