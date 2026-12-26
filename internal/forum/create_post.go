package forum

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (h *Handler) savePost(parent context.Context, topicID, authorID int64, input postInput) (createdPost, error) {
	ctx, cancel := context.WithTimeout(parent, 15 * time.Second)
	defer cancel()

	var post createdPost
	err := pgx.BeginFunc(ctx, h.db, func(tx pgx.Tx) error {
		err := tx.QueryRow(
			ctx,
			`INSERT INTO posts (topic_id, author_id, title, content)
			VALUES ($1, $2, $3, $4)
			RETURNING id, topic_id, status, created_at`,
			topicID, authorID, input.title, input.content,
		).Scan(&post.ID, &post.TopicID, &post.Status, &post.CreatedAt)

		if err != nil {
			return err
		}

		for i, img := range input.images {
			_, err = tx.Exec(
				ctx,
				`INSERT INTO post_images
					(post_id, position, media_type, image_data, alt_text)
				VALUES ($1, $2, $3, $4, NULLIF($5::text, ''))`,
				post.ID, int16(i + 1), img.mediaType, img.data, img.altText,
			)
			
			if err != nil {
				return err
			}
		}

		return nil
	})

	return post, err
}

func (h *Handler) CreatePost(w http.ResponseWriter, r *http.Request, authorID int64) {
	if !h.validOrigin(r) {
		http.Error(w, "Missing or untrusted origin", http.StatusForbidden)
		return
	}

	topicID, err := strconv.ParseInt(r.PathValue("topicID"), 10, 64)
	if err != nil || topicID <= 0 {
		http.Error(w, "Invalid topic ID", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5 * time.Second)
	var exists bool

	err = h.db.QueryRow(
		ctx,
		`SELECT EXISTS (SELECT 1 FROM topics WHERE id = $1)`,
		topicID,
	).Scan(&exists)
	cancel()

	if err != nil {
		postError(w, err)
		return
	}
	if !exists {
		http.Error(w, "Topic not found", http.StatusNotFound)
		return
	}

	input, problem := h.readPost(w, r)
	if problem != nil {
		http.Error(w, problem.message, problem.code)
		return
	}

	post, err := h.savePost(r.Context(), topicID, authorID, input)
	if err != nil {
		var dbErr *pgconn.PgError

		if errors.As(err, &dbErr) && dbErr.Code == "23503" {
			http.Error(w, "Topic or author no longer exists", http.StatusNotFound)
			return
		}

		postError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(post); err != nil {
		log.Printf("Write created post response: %v", err)
	}
}