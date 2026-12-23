package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func meHandler(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")

		cookie, err := r.Cookie("cvwo_session")
		if err != nil || cookie.Value == "" {
			http.Error(w, "Not authenticated", http.StatusUnauthorized)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 5 * time.Second)
		defer cancel()

		tokenHash := sha256.Sum256([]byte(cookie.Value))
		var user SigninResponse

		err = db.QueryRow(
			ctx,
			`SELECT u.id, u.username, u.is_super_admin
			FROM sessions s
			JOIN users u ON u.id = s.user_id
			WHERE s.token_hash = $1 AND s.expires_at > NOW()`,
			tokenHash[:],
		).Scan(&user.ID, &user.Username, &user.IsSuperAdmin)

		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Not authenticated", http.StatusUnauthorized)
			return 
		}

		if err != nil {
			log.Printf("Failed to look up session: %v", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(user)
	}
}