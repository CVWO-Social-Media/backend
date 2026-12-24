package admin

import (
	"context"
	"net/http"
)

func (h *Handler) GetTopic(w http.ResponseWriter, r *http.Request) {
	id, ok := topicID(w, r)

	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), dbTimeout)
	defer cancel()

	topic, err := scanTopic(
		h.db.QueryRow(
			ctx,
			`SELECT id, name, description, created_at
			FROM topics
			WHERE id = $1`,
			id,
		),
	)

	if err != nil {
		topicError(w, "Get topic", err)
		return
	}

	writeJSON(w, http.StatusOK, topic)
}