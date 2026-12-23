package auth

import (
	"context"
	"errors"
	"net/http"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"
)

func (h *Handler) SignUp(w http.ResponseWriter, r *http.Request) {
	req, ok := readCredentials(w, r)
	if !ok {
		return
	}

	if !usernamePattern.MatchString(req.Username) {
		http.Error(w, "Username must be 3-30 lowercase letters, numbers or underscores", http.StatusBadRequest)
		return
	}

	if utf8.RuneCountInString(req.Password) < 12 || len(req.Password) > 1024 {
		http.Error(w, "Password must be at least 12 characters and at most 1024 bytes", http.StatusBadRequest)
		return
	}

	passwordHash, err := hashPassword(req.Password)

	if err != nil {
		serverError(w, "Hash password", err)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), dbTimeout)
	defer cancel()

	var user User

	err = h.db.QueryRow(
		ctx,
		`INSERT INTO users (username, password_hash)
		VALUES ($1, $2)
		RETURNING id, username, is_super_admin`,
		req.Username,
		passwordHash,
	).Scan(&user.ID, &user.Username, &user.IsSuperAdmin)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			http.Error(w, "Username already exists", http.StatusConflict)
			return
		}

		serverError(w, "Create user", err)
		return
	}

	writeUser(w, http.StatusCreated, user)
}
