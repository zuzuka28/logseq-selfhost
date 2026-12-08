package web

import (
	"errors"
	"net/http"
	"strings"

	modelidentity "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/identity"
	modelasset "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/pluginasset"
	modelprofile "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/profile"
	modelsession "github.com/zuzuka28/logseq-selfhost/gateway/internal/model/session"
)

type requestFailure struct {
	status  int
	message string
}

func (failure requestFailure) Error() string { return failure.message }

func invalidRequest(w http.ResponseWriter, _ *http.Request, _ error) {
	http.Error(w, "Invalid request", http.StatusBadRequest)
}

func (h *Handler) respondControlError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, modelprofile.ErrInvalid) || errors.Is(err, modelasset.ErrInvalid) {
		http.Error(w, "Invalid profile document", http.StatusBadRequest)
		return
	}

	if errors.Is(err, modelidentity.ErrDenied) {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}

	h.logger.WarnContext(r.Context(), "authentication unavailable")
	http.Error(w, "Authentication unavailable", http.StatusBadGateway)
}

func (h *Handler) respondRequestError(w http.ResponseWriter, r *http.Request, err error) {
	if failure, ok := errors.AsType[requestFailure](err); ok {
		http.Error(w, failure.message, failure.status)
		return
	}

	h.denyRequest(w, r, err)
}

func (h *Handler) denyRequest(w http.ResponseWriter, r *http.Request, err error) {
	if !errors.Is(err, modelsession.ErrNotFound) && !errors.Is(err, modelidentity.ErrDenied) {
		h.logger.WarnContext(r.Context(), "session authorization unavailable")
	}

	if isSyncPath(r.URL.Path) || strings.HasPrefix(r.URL.Path, "/selfhost/") ||
		strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
		http.Error(w, "Login required", http.StatusUnauthorized)
		return
	}

	http.Redirect(w, r, "/selfhost/login", http.StatusFound)
}
