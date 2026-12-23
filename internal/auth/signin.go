package auth

import (
	"context"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
)

func (h *Handler) SignIn(w http.ResponseWriter, r *http.Request) {
	req, ok := readCredentials(w, r)
	if !ok {
		return
	}

	if req.Username == "" || req.Password == "" {
		http.Error(w, "Username and password are required", http.StatusBadRequest)
		return
	}

	if !usernamePattern.MatchString(req.Username) || len(req.Password) > 1024 {
		http.Error(w, "Invalid username or password", http.StatusUnauthorized)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), dbTimeout)
	defer cancel()

	var user User
	var passwordHash string

	err := h.db.QueryRow(
		ctx,
		`SELECT id, username, is_super_admin, password_hash
		FROM users
		WHERE username = $1`,
		req.Username,
	).Scan(&user.ID, &user.Username, &user.IsSuperAdmin, &passwordHash)

	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "Invalid username or password", http.StatusUnauthorized)
		return
	}

	if err != nil {
		serverError(w, "Find user", err)
		return
	}

	match, err := verifyPassword(req.Password, passwordHash)

	if err != nil {
		serverError(w, "Verify password", err)
		return
	}

	if !match {
		http.Error(w, "Invalid username or password", http.StatusUnauthorized)
		return
	}

	if err := h.createSession(ctx, w, r, user.ID); err != nil {
		serverError(w, "Create session", err)
		return
	}

	writeUser(w, http.StatusOK, user)
}
