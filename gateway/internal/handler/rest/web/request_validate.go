package web

import "net/http"

func (h *Handler) validateRequest(r *http.Request) error {
	err := h.validateRequestHost(r)
	if err != nil {
		return err
	}

	err = validateRequestPath(r)
	if err != nil {
		return err
	}

	return h.validateRequestOrigin(r)
}

func (h *Handler) validateRequestHost(r *http.Request) error {
	if r.Host != h.host {
		return requestFailure{status: http.StatusMisdirectedRequest, message: "Wrong tenant host"}
	}

	return nil
}

func validateRequestPath(r *http.Request) error {
	if !isCanonicalPath(r.URL) {
		return requestFailure{status: http.StatusBadRequest, message: "Invalid path"}
	}

	return nil
}

func (h *Handler) validateRequestOrigin(r *http.Request) error {
	if isPluginAssetRead(r) || h.isAllowedOrigin(r) {
		return nil
	}

	return requestFailure{status: http.StatusForbidden, message: "Origin denied"}
}
