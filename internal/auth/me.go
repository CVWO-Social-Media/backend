package auth

import "net/http"

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	user, ok := h.requireUser(w, r)

	if !ok {
		return
	}

	writeUser(w, http.StatusOK, user)
}
