package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	db, err := connectDB(context.Background())

	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	log.Println("Connect to PostgreSQL")

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := db.Ping(ctx); err != nil {
			http.Error(w, "Database unavailable", http.StatusServiceUnavailable)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status": "ok"}`)
	})

	mux.HandleFunc("POST /api/v1/auth/sign-up", signupHandler(db))
	mux.HandleFunc("POST /api/v1/auth/sign-in", signinHandler(db))
	mux.HandleFunc("GET /api/v1/auth/me", meHandler(db))
	mux.HandleFunc("POST /api/v1/auth/signout", signoutHandler(db))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("Server running on http://localhost:%s", port)
	log.Fatal(server.ListenAndServe())
}
