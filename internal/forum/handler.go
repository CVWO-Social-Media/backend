package forum

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	db             *pgxpool.Pool
	frontendOrigin string
	uploadSlot     chan struct{}
}

func New(db *pgxpool.Pool) *Handler {
	return &Handler{
		db:             db,
		frontendOrigin: strings.TrimRight(os.Getenv("FRONTEND_URL"), "/"),
		uploadSlot:     make(chan struct{}, 1),
	}
}

func (h *Handler) validOrigin(r *http.Request) bool {
	origins := r.Header.Values("Origin")
	if len(origins) != 1 || origins[0] == "" || origins[0] == "null" {
		return false
	}
	if h.frontendOrigin != "" {
		return origins[0] == h.frontendOrigin
	}

	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}

	return origins[0] == scheme+"://"+r.Host
}

func postError(w http.ResponseWriter, err error) {
	log.Printf("Create post: %v", err)
	http.Error(w, "Could not create post", http.StatusInternalServerError)
}