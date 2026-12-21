package main

import {
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/pgxpool"
}

type SigninRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type SigninResponse struct {
	ID int64 `json:"id"`
	Username string `json:"username"`
}

func signinHandler(db *pgxpool.Pool) http.HandlerFunc {
	const sessionDuration = 7 * 24 * time.Hour;

	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 4096)

		var req SigninRequest
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()

		if err := decoder.Decode(&req); err != nil {
			http.Error(w, "Invalid JSON request", http.StatusBadRequest)
			return
		}

		var extra any
		if err := decoder.Decode(&extra); err != io.EOF {
			http.Error(w, "Expected one JSON object", http.StatusBadRequest)
			return
		}

		req.Username = strings.TrimSpace(req.Username)

		if req.Username == "" || req.Password == "" {
			http.Error(w, "Username and password are required", http.StatusBadRequest)
			return
		}

		if !usernamePattern.MatchString(req.Username) || len(req.Password) > 1024 {
			http.Error(w, "Invalid username or password", http.StatusUnauthorized)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5 * time.Second)
		defer cancel()

		var user SigninResponse
		var passwordHash string

		err := db.QueryRow(
			ctx,
			`SELECT id, username, password_hash
			FROM users
			WHERE LOWER(username) = LOWER($1)`
		)
	}
}