package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	cookieName      = "cvwo_session"
	sessionDuration = 7 * 24 * time.Hour
)

func (h *Handler) sessionCookie(r *http.Request) *http.Cookie {
	return &http.Cookie{
		Name:     cookieName,
		Path:     "/",
		HttpOnly: true,
		Secure:   h.secureCookies || r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
	}
}

func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func (h *Handler) createSession(
	ctx context.Context,
	w http.ResponseWriter,
	r *http.Request,
	userID int64,
) error {
	var raw [32]byte

	if _, err := rand.Read(raw[:]); err != nil {
		return err
	}

	cookie := h.sessionCookie(r)

	cookie.Value = base64.RawURLEncoding.EncodeToString(raw[:])

	cookie.Expires = time.Now().Add(sessionDuration)
	cookie.MaxAge = int(sessionDuration.Seconds())

	_, err := h.db.Exec(
		ctx,
		`INSERT INTO sessions (
			user_id,
			token_hash,
			expires_at
		)
		VALUES ($1, $2, $3)`,
		userID,
		hashToken(cookie.Value),
		cookie.Expires,
	)

	if err != nil {
		return err
	}

	http.SetCookie(w, cookie)

	return nil
}

func (h *Handler) requireUser(w http.ResponseWriter, r *http.Request) (User, bool) {
	w.Header().Set("Cache-Control", "no-store")

	cookie, err := r.Cookie(cookieName)

	if err != nil || cookie.Value == "" {
		http.Error(w, "Not authenticated", http.StatusUnauthorized)
		return User{}, false
	}

	ctx, cancel := context.WithTimeout(r.Context(), dbTimeout)
	defer cancel()

	var user User

	err = h.db.QueryRow(
		ctx,
		`SELECT u.id, u.username, u.is_super_admin
		FROM sessions s
		JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1 AND s.expires_at > NOW()`,
		hashToken(cookie.Value),
	).Scan(&user.ID, &user.Username, &user.IsSuperAdmin)

	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "Not authenticated", http.StatusUnauthorized)
		return User{}, false
	}

	if err != nil {
		serverError(w, "Look up session", err)
		return User{}, false
	}

	return user, true
}
