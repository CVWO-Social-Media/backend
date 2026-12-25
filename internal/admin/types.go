package admin

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

type Topic struct {
	ID int64 `json:"id"`
	Name string `json:"name"`
	Description string `json:"description"`
	CreatedAt time.Time `json:"createdAt"`
}

type topicInput struct {
	Name *string
	Description *string
}

type topicAdminUser struct {
	ID int64 `json:"id"`
	Username string `json:"username"`
}

func scanTopic(row pgx.Row) (Topic, error) {
	var topic Topic

	err := row.Scan(&topic.ID, &topic.Name, &topic.Description, &topic.CreatedAt)

	return topic, err
}

func readTopicInput(w http.ResponseWriter, r *http.Request) (topicInput, bool) {
	var input topicInput

	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))

	if err != nil || mediaType != "application/json" {
		http.Error(w, "Expected application/json", http.StatusUnsupportedMediaType)
		return input, false
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 8 << 10))

	if err != nil {
		var tooLarge *http.MaxBytesError

		if errors.As(err, &tooLarge) {
			http.Error(w, "Request body too large", http.StatusRequestEntityTooLarge)
		} else {
			http.Error(w, "Could not read request body", http.StatusBadRequest)
		}

		return input, false
	}

	var fields map[string]*string 

	if !utf8.Valid(body) || json.Unmarshal(body, &fields) != nil || len(fields) == 0 {
		http.Error(w, "Expected a JSON object with name or description", http.StatusBadRequest)
		return input, false
	}

	for key, value := range fields {
		if value == nil || strings.ContainsRune(*value, '\x00') {
			http.Error(w, "Topic fields must be valid strings", http.StatusBadRequest)
			return input, false
		}

		s := strings.TrimSpace(*value)

		switch key {
		case "name":
			if s == "" || utf8.RuneCountInString(s) > 80 {
				http.Error(w, "Name must be 1 to 80 characters", http.StatusBadRequest)
				return input, false
			}

			input.Name = &s
		
		case "description":
			if utf8.RuneCountInString(s) > 240 {
				http.Error(w, "Description cannot exceed 240 characters", http.StatusBadRequest)
				return input, false
			}

			input.Description = &s
		
		default:
			http.Error(w, "Unknown topic field", http.StatusBadRequest)
			return input, false
		}
	}

	if r.Method == http.MethodPost && input.Name == nil {
		http.Error(w, "Name is required", http.StatusBadRequest)
		return input, false
	}

	return input, true
}