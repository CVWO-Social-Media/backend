package main

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"cvwo-backend/internal/auth"
	"cvwo-backend/internal/admin"
	"cvwo-backend/internal/forum"
)

func routes(db *pgxpool.Pool, secureCookies bool) http.Handler {
	mux := http.NewServeMux()

	authHandler := auth.New(db, secureCookies)
	adminHandler := admin.New(db)
	forumHandler := forum.New(db)

	// Health
	mux.HandleFunc("GET /health", healthHandler(db))

	// Authentication
	mux.HandleFunc("POST /api/v1/auth/sign-up", authHandler.SignUp)
	mux.HandleFunc("POST /api/v1/auth/sign-in", authHandler.SignIn)
	mux.HandleFunc("POST /api/v1/auth/signout", authHandler.SignOut)
	mux.HandleFunc("GET /api/v1/auth/me", authHandler.Me)

	// Topic management
	mux.HandleFunc("GET /api/v1/admin/topics", authHandler.RequireSuperAdmin(adminHandler.ListTopics))
	mux.HandleFunc("GET /api/v1/admin/topics/{id}", authHandler.RequireSuperAdmin(adminHandler.GetTopic))
	mux.HandleFunc("POST /api/v1/admin/topics", authHandler.RequireSuperAdmin(adminHandler.CreateTopic))
	mux.HandleFunc("PATCH /api/v1/admin/topics/{id}", authHandler.RequireSuperAdmin(adminHandler.UpdateTopic))
	mux.HandleFunc("DELETE /api/v1/admin/topics/{id}", authHandler.RequireSuperAdmin(adminHandler.DeleteTopic))

	// Topic admin management
	mux.HandleFunc("GET /api/v1/admin/topics/{id}/admins", authHandler.RequireSuperAdmin(adminHandler.ListTopicAdmins))

	mux.HandleFunc("GET /api/v1/admin/topics/{id}/admin-candidates", authHandler.RequireSuperAdmin(adminHandler.SearchTopicAdminCandidates))

	mux.HandleFunc("PUT /api/v1/admin/topics/{id}/admins/{userID}",	authHandler.RequireSuperAdmin(adminHandler.AssignTopicAdmin))

	mux.HandleFunc("DELETE /api/v1/admin/topics/{id}/admins/{userID}", authHandler.RequireSuperAdmin(adminHandler.RemoveTopicAdmin))

	// Posts
	mux.HandleFunc("POST /api/v1/topics/{topicID}/posts", authHandler.RequireUser(forumHandler.CreatePost))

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
