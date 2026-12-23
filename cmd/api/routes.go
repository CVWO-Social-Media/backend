package main

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"cvwo-backend/internal/auth"
)

func routes(db *pgxpool.Pool, secureCookies bool) http.Handler {
	mux := http.NewServeMux()

	h := auth.New(db, secureCookies)

	// Health
	mux.HandleFunc("GET /health", healthHandler(db))

	// Authentication
	mux.HandleFunc("POST /api/v1/auth/sign-up", h.SignUp)
	mux.HandleFunc("POST /api/v1/auth/sign-in", h.SignIn)
	mux.HandleFunc("POST /api/v1/auth/signout", h.SignOut)
	mux.HandleFunc("GET /api/v1/auth/me", h.Me)

	return mux
}

func healthHandler(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := db.Ping(ctx); err != nil {
			http.Error(w, "Database unavailable", http.StatusServiceUnavailable)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status": "ok"}`)
	}
}
