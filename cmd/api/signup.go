package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SignupRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type SignupResponse struct {
	ID           int64  `json:"id"`
	Username     string `json:"username"`
	IsSuperAdmin bool   `json:"isSuperAdmin"`
}

var usernamePattern = regexp.MustCompile(
	`^[a-z0-9_]{3,30}$`,
)

func signupHandler(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 4096)

		var req SignupRequest
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()

		if err := decoder.Decode(&req); err != nil {
			http.Error(w, "Invalid JSON request", http.StatusBadRequest)
			return
		}

		var extra any
		if err := decoder.Decode(&extra); err != io.EOF {
			http.Error(w, "Expected one JSON Object", http.StatusBadRequest)
			return
		}

		req.Username = strings.TrimSpace(req.Username)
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
			log.Printf("Password hashing failed: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		var user SignupResponse

		err = db.QueryRow(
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

			log.Printf("Failed to create user: %v", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(user)
	}
}
