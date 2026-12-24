package admin

import (
	"context"
	"net/http"
	"strings"
	"unicode/utf8"
)

func (h *Handler) ListTopics(w http.ResponseWriter, r *http.Request) {
	search := strings.TrimSpace(r.URL.Query().Get("search"))

	if !utf8.ValidString(search) || strings.ContainsRune(search, '\x00') || utf8.RuneCountInString(search) > 80 {
		http.Error(w, "Invalid topic search", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), dbTimeout)
	defer cancel()

	rows, err := h.db.Query(
		ctx,
		`SELECT id, name, description, created_at
		FROM topics
		WHERE strpos(lower(name), lower($1::text)) > 0
		ORDER BY lower(name), id`,
		search,
	)

	if err != nil {
		topicError(w, "List topics", err)
		return
	}

	defer rows.Close()

	topics := make([]Topic, 0)

	for rows.Next() {
		topic, err := scanTopic(rows)

		if err != nil {
			topicError(w, "Scan topic", err)
			return
		}

		topics = append(topics, topic)
	}

	if err := rows.Err(); err != nil {
		topicError(w, "Read topics", err)
		return
	}

	writeJSON(w, http.StatusOK, topics)
}