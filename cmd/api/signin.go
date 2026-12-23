package main

import (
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

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SigninRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type SigninResponse struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	IsSuperAdmin bool `json:"isSuperAdmin"`
}

func signinHandler(db *pgxpool.Pool) http.HandlerFunc {
	const sessionDuration = 7 * 24 * time.Hour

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

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		var user SigninResponse
		var passwordHash string

		err := db.QueryRow(
			ctx,
			`SELECT id, username, password_hash, is_super_admin
			FROM users
			WHERE username = $1`,
			req.Username,
		).Scan(&user.ID, &user.Username, &passwordHash, &user.IsSuperAdmin)

		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				http.Error(w, "Invalid username or password", http.StatusUnauthorized)
				return
			}

			log.Printf("Failed to find user: %v", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		match, err := verifyPassword(req.Password, passwordHash)
		if err != nil {
			log.Printf("Password verification failed: %v", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		if !match {
			http.Error(w, "Invalid username or password", http.StatusUnauthorized)
			return
		}

		randomBytes := make([]byte, 32)

		if _, err := rand.Read(randomBytes); err != nil {
			log.Printf("Failed to generate session token: %v", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		token := base64.RawURLEncoding.EncodeToString(randomBytes)
		tokenHash := sha256.Sum256([]byte(token))
		expiresAt := time.Now().Add(sessionDuration)

		_, err = db.Exec(
			ctx,
			`INSERT INTO sessions (user_id, token_hash, expires_at)
			VALUES ($1, $2, $3)`,
			user.ID,
			tokenHash[:],
			expiresAt,
		)

		if err != nil {
			log.Printf("Failed to create session: %v", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		http.SetCookie(w, &http.Cookie{
			Name:     "cvwo_session",
			Value:    token,
			Path:     "/",
			HttpOnly: true,
			Secure:   os.Getenv("APP_ENV") == "production",
			SameSite: http.SameSiteLaxMode,
			Expires:  expiresAt,
			MaxAge:   int(sessionDuration.Seconds()),
		})

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(user)
	}
}
