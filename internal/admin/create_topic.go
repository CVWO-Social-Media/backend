
package admin

import (
	"context"
	"net/http"
	"strconv"
)

func (h *Handler) CreateTopic (w http.ResponseWriter, r *http.Request) {
	input, ok := readTopicInput(w, r)

	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), dbTimeout)
	defer cancel()

	topic, err := scanTopic(
		h.db.QueryRow(
			ctx,
			`INSERT INTO topics (name, description)
			VALUES ($1, COALESCE($2::text, ''))
			RETURNING id, name, description, created_at`,
			input.Name,
			input.Description,
		),
	)

	if err != nil {
		topicError(w, "Create toppic", err)
		return
	}

	w.Header().Set("Location", "/api/v1/admin/topics/" + strconv.FormatInt(topic.ID, 10))

	writeJSON(w, http.StatusCreated, topic)
}