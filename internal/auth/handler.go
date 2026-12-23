package auth

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const dbTimeout = 5 * time.Second

type Handler struct {
	db            *pgxpool.Pool
	secureCookies bool
}

func New(db *pgxpool.Pool, secureCookies bool) *Handler {
	return &Handler{
		db:            db,
		secureCookies: secureCookies,
	}
}

type User struct {
	ID           int64  `json:"id"`
	Username     string `json:"username"`
	IsSuperAdmin bool   `json:"isSuperAdmin"`
}

func writeUser(w http.ResponseWriter, status int, user User) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(user); err != nil {
		log.Printf("write user response: %v", err)
	}
}

func serverError(w http.ResponseWriter, operation string, err error) {
	log.Printf("%s: %v", operation, err)
	http.Error(w, "Internal server error", http.StatusInternalServerError)
}
