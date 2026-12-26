package forum

import (
	"bytes"
	"time"
)

type postInput struct {
	title   string
	content string
	images  []postImage
}

type postImage struct {
	mediaType string
	data      []byte
	altText   string
}

type createdPost struct {
	ID        int64     `json:"id"`
	TopicID   int64     `json:"topicId"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
}

type inputError struct {
	code    int
	message string
}

type imageBuffer struct {
	buf      bytes.Buffer
	overflow bool
}
