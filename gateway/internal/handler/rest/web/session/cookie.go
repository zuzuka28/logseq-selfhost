package session

import "net/http"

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
