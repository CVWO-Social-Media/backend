package auth

import (
	"context"
	"net/http"
	"time"
)

func (h *Handler) SignOut(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	cookie, err := r.Cookie(cookieName)

	if err == nil && cookie.Value != "" {
		ctx, cancel := context.WithTimeout(r.Context(), dbTimeout)
		defer cancel()

		_, err = h.db.Exec(
			ctx,
			`DELETE FROM sessions
			WHERE token_hash = $1`,
			hashToken(cookie.Value),
		)

		if err != nil {
			serverError(w, "Delete session", err)
			return
		}
	}

	expired := h.sessionCookie(r)

	expired.MaxAge = -1
	expired.Expires = time.Unix(1, 0)

	http.SetCookie(w, expired)

	w.WriteHeader(http.StatusNoContent)
}
