package main

import (
	"context"
	"crypto/sha256"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func signoutHandler(db *pgxpool.Pool) http.HandlerFunc {
	secureCookie := os.Getenv("APP_ENV") == "production"

	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")

		cookie, err := r.Cookie("cvwo_session")
		if err == nil && cookie.Value != "" {
			ctx, cancel := context.WithTimeout(r.Context(), 5 * time.Second)
			defer cancel()

			tokenHash := sha256.Sum256([]byte(cookie.Value))
			_, err = db.Exec(
				ctx,
				`DELETE FROM sessions WHERE token_hash = $1`,
				tokenHash[:],
			)

			if err != nil {
				log.Printf("Failed to delete session: %v", err)
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
		}

		http.SetCookie(w, &http.Cookie{
			Name: "cvwo_session",
			Value: "",
			Path: "/",
			HttpOnly: true,
			Secure: secureCookie || r.TLS != nil,
			SameSite: http.SameSiteLaxMode,
			MaxAge: -1,
			Expires: time.Unix(1, 0),
		})
		w.WriteHeader(http.StatusNoContent)
	}
}