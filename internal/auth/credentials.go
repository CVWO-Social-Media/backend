package auth

import (
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"strings"
)

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

var usernamePattern = regexp.MustCompile(`^[a-z0-9_]{3,30}$`)

func readCredentials(w http.ResponseWriter, r *http.Request) (credentials, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, 4096)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var req credentials

	if err := decoder.Decode(&req); err != nil {
		http.Error(w, "Invalid JSON request", http.StatusBadRequest)
		return credentials{}, false
	}

	var extra any

	if err := decoder.Decode(&extra); err != io.EOF {
		http.Error(w, "Expected one JSON object", http.StatusBadRequest)
		return credentials{}, false
	}

	req.Username = strings.TrimSpace(req.Username)
	return req, true
}
