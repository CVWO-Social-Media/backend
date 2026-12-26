package forum

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	maxImages = 5
	maxImageBytes = 5 << 20
	maxFormBytes = 26 << 20
	maxTextBytes = 128 << 10
)

func badInput(message string) *inputError {
	return &inputError{http.StatusBadRequest, message}
}

func tooLarge(message string) *inputError {
	return &inputError{http.StatusRequestEntityTooLarge, message}
}

func readError(err error) *inputError {
	var limit *http.MaxBytesError
	if errors.As(err, &limit) {
		return tooLarge("Post request is too large")
	}
	return badInput("Could not read post request")
}

func validText(s string, max int) bool {
	return utf8.ValidString(s) && !strings.ContainsRune(s, 0) && utf8.RuneCountInString(s) <= max
}

func (input *postInput) readForm(r *http.Request) *inputError {
	reader, err := r.MultipartReader()
	if err != nil {
		return badInput("Invalid multipart boundary")
	}

	fields := make(map[string]string)
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			return readError(err)
		}

		name := part.FormName()
		switch name {
		case "images":
			if len(input.images) >= maxImages {
				return tooLarge("At most five images are allowed")
			}
			if part.FileName() == "" {
				return badInput("Each images part must be a file")
			}

			img, problem := readImage(part)
			if problem != nil {
				return problem
			}
			input.images = append(input.images, img)

		case "title", "content", "altTexts":
			if _, exists := fields[name]; exists || part.FileName() != "" {
				return badInput("Expected one text value per field")
			}

			data, err := io.ReadAll(io.LimitReader(part, maxTextBytes + 1))
			if err != nil {
				return readError(err)
			}
			if len(data) > maxTextBytes {
				return tooLarge("Text field too large")
			}
			if !utf8.Valid(data) {
				return badInput("Invalid UTF-8 in form")
			}
			fields[name] = string(data)
		
		default:
			return badInput("Unexpected form field")
		}
	}

	if _, err := io.Copy(io.Discard, r.Body); err != nil {
		return readError(err)
	}

	input.title = fields["title"]
	input.content = fields["content"]

	if raw, ok := fields["altTexts"]; ok {
		var descriptions []*string
		if json.Unmarshal([]byte(raw), &descriptions) != nil ||	descriptions == nil || len(descriptions) != len(input.images) {
			return badInput("altTexts must be a JSON array with one string per image")
		}

		for i, value := range descriptions {
			if value == nil || !validText(*value, 250) {
				return badInput("Each alt text must be a string of at most 250 characters")
			}
			input.images[i].altText = strings.TrimSpace(*value)
		}
	}
	
	return nil
}

func (h *Handler) readPost(w http.ResponseWriter, r *http.Request) (postInput, *inputError) {
	var input postInput
	kind, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil {
		return input, &inputError{http.StatusUnsupportedMediaType, "Invalid Content-Type"}
	}

	controller := http.NewResponseController(w)
	if err := controller.SetReadDeadline(time.Now().Add(90 * time.Second)); err == nil {
		defer controller.SetReadDeadline(time.Time{})
	}

	switch kind {
	case "application/json":
		r.Body = http.MaxBytesReader(w, r.Body, maxTextBytes)
		data, err := io.ReadAll(r.Body)
		if err != nil {
			return input, readError(err)
		}

		var fields map[string]string
		if !utf8.Valid(data) || json.Unmarshal(data, &fields) != nil {
			return input, badInput("Expected a JSON object with title and content")
		}
		for name := range fields {
			if name != "title" && name != "content" {
				return input, badInput("Unexpected JSON field")
			}
		}

		input.title = fields["title"]
		input.content = fields["content"]
	
	case "multipart/form-data":
		if r.ContentLength > maxFormBytes {
			return input, tooLarge("Multipart request exceeds 26 MiB")
		}

		select {
		case h.uploadSlot <- struct{}{}:
			defer func() { <- h.uploadSlot }()
		
		default:
			return input, &inputError{http.StatusServiceUnavailable, "Upload busy, please retry"}
		}

		r.Body = http.MaxBytesReader(w, r.Body, maxFormBytes)
		if problem := input.readForm(r); problem != nil {
			return input, problem
		}

	default:
		return input, &inputError{http.StatusUnsupportedMediaType, "Use JSON or multipart/form-data"}
	}

	input.title = strings.TrimSpace(input.title)
	input.content = strings.TrimSpace(input.content)
	
	if input.title == "" || !validText(input.title, 150) {
		return input, badInput("Title must contain 1 to 150 characters")
	}

	if input.content == "" || !validText(input.content, 10000) {
		return input, badInput("Content must contain 1 to 10000 characters")
	}

	return input, nil
}