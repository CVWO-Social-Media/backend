package admin

import (
	"context"
	"net/http"
)

func (h *Handler) UpdateTopic(w http.ResponseWriter, r *http.Request) {
	id, ok := topicID(w, r)

	if !ok {
		return
	}

	input, ok := readTopicInput(w, r)

	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), dbTimeout)
	defer cancel()

	topic, err := scanTopic(
		h.db.QueryRow(
			ctx,
			`UPDATE topics
			SET
				name = COALESCE($2::text, name),
				description = COALESCE($3::text, description)
			WHERE id = $1
			RETURNING id, name, description, created_at`,
			id, input.Name, input.Description,
		),
	)

	if err != nil {
		topicError(w, "Update topic", err)
		return
	}

	writeJSON(w, http.StatusOK, topic)
}