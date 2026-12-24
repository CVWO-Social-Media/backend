package admin

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const dbTimeout = 5 * time.Second

type Handler struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Handler {
	return &Handler{
		db: db,
	}
}

func topicID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	if err != nil || id <= 0 {
		http.Error(w, "Invalid topic ID", http.StatusBadRequest)
		return 0, false
	}

	return id, true
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Encode topic response: %v", err)
	}
}

func topicError(w http.ResponseWriter, operation string, err error) {
	var pgErr *pgconn.PgError

	switch {
	case errors.Is(err, pgx.ErrNoRows):
		http.Error(w, "Topic not found", http.StatusNotFound)
	
	case errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "topics_name_lower_idx":
		http.Error(w, "Topic name already exists", http.StatusConflict)
	
	case errors.As(err, &pgErr) && pgErr.Code == "23503":
		http.Error(w, "Topic is still in use", http.StatusConflict)

	default:
		log.Printf("%s: %v", operation, err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}