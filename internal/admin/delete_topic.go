package admin

import (
	"context"
	"net/http"
)

func (h *Handler) DeleteTopic(w http.ResponseWriter, r *http.Request) {
	id, ok := topicID(w, r)

	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), dbTimeout)
	defer cancel()

	result, err := h.db.Exec(
		ctx,
		`DELETE FROM topics
		WHERE id = $1`,
		id,
	)

	if err != nil {
		topicError(w, "Delete topic", err)
		return
	}

	if result.RowsAffected() == 0 {
		http.Error(w, "Topic not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}