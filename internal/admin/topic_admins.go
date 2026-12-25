package admin

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"
)

func (h *Handler) topicUsers(
	w http.ResponseWriter,
	r *http.Request,
	query string,
	args ...any,
) {
	id, ok := topicID(w, r)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), dbTimeout)
	defer cancel()

	var exists bool

	err := h.db.QueryRow(
		ctx,
		`SELECT EXISTS (SELECT 1 FROM topics WHERE id = $1)`, 
		id,
	).Scan(&exists)

	if err != nil {
		topicError(w, "Check topic", err)
		return
	}

	if !exists {
		http.Error(w, "Topic not found", http.StatusNotFound)
		return
	}

	rows, err := h.db.Query(ctx, query, append([]any{id}, args...)...)
	if err != nil {
		topicError(w, "List topic users", err)
		return
	}
	defer rows.Close()

	users := make([]topicAdminUser, 0)

	for rows.Next() {
		var user topicAdminUser
		
		if err := rows.Scan(&user.ID, &user.Username); err != nil {
			topicError(w, "Scan topic user", err)
			return
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		topicError(w, "Read topic users", err)
		return
	}

	writeJSON(w, http.StatusOK, users)
}

func (h *Handler) ListTopicAdmins(w http.ResponseWriter, r *http.Request) {
	h.topicUsers(w, r,
	`SELECT u.id, u.username
	FROM topic_admins a
	JOIN users u ON u.id = a.user_id
	WHERE a.topic_id = $1
	ORDER BY lower(u.username), u.id`)
}

func (h *Handler) SearchTopicAdminCandidates(w http.ResponseWriter, r *http.Request) {
	search := strings.TrimSpace(r.URL.Query().Get("search"))

	if search == "" || !utf8.ValidString(search) || strings.ContainsRune(search, '\x00') || utf8.RuneCountInString(search) > 30 {
		http.Error(w, "Enter a username of 1 to 30 characters", http.StatusBadRequest)
		return
	}
	
	h.topicUsers(w, r,
	`SELECT u.id, u.username
	FROM users u
	WHERE strpos(lower(u.username), lower($2::text)) > 0
		AND NOT EXISTS (
			SELECT 1
			FROM topics_admins a
			WHERE a.topic_id = $1
			AND a.user_id = u.id
		)
	ORDER BY (lower(u.username) = lower($2::text)) DESC, lower(u.username), u.id
	LIMIT 20`, search)
}

func (h *Handler) changeTopicAdmin(w http.ResponseWriter, r *http.Request, query string) {
	id, ok := topicID(w, r)
	if !ok {
		return
	}

	userID, err := strconv.ParseInt(r.PathValue("userID"), 10, 64)
	if err != nil || userID <= 0 {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), dbTimeout)
	defer cancel()

	if _, err := h.db.Exec(ctx, query, id, userID); err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			http.Error(w, "Topic or user no longer exists", http.StatusNotFound)
			return
		}

		topicError(w, "Change topic admin", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) AssignTopicAdmin(w http.ResponseWriter, r *http.Request) {
	h.changeTopicAdmin(w, r,
	`INSERT INTO topic_admins (topic_id, user_id)
	VALUES ($1, $2)
	ON CONFLICT (topic_id, user_id) DO NOTHING`)
}

func (h *Handler) RemoveTopicAdmin(w http.ResponseWriter, r *http.Request) {
	h.changeTopicAdmin(w, r,
	`DELETE FROM topic_admins
	WHERE topic_id = $1 AND user_id = $2`)
}