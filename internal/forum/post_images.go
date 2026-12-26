package forum

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"mime"
	"mime/multipart"
	"net/http"

	"github.com/disintegration/imaging"
)

const maxPixels = 16_000_100

func (b *imageBuffer) Write(p []byte) (int, error) {
	if len(p) > maxImageBytes - b.buf.Len() {
		b.overflow = true
		return 0, io.ErrShortWrite
	}
	return b.buf.Write(p)
}

func readImage(part *multipart.Part) (postImage, *inputError) {
	raw, err := io.ReadAll(io.LimitReader(part, maxImageBytes + 1))
	if err != nil {
		return postImage{}, readError(err)
	}
	if len(raw) > maxImageBytes {
		return postImage{}, tooLarge("Each image must be at most 5 MiB")
	}
	if len(raw) == 0 {
		return postImage{}, badInput("Empty image")
	}

	kind := http.DetectContentType(raw)
	if kind != "image/jpeg" && kind != "image/png" {
		return postImage{}, &inputError{http.StatusUnsupportedMediaType, "Only JPEG and PNG images are allowed"}
	}

	if header := part.Header.Get("Content-Type"); header != "" {
		declared, _, err := mime.ParseMediaType(header)
		if err != nil || (declared != "application/octet-stream" && declared != kind) {
			return postImage{}, &inputError{http.StatusUnsupportedMediaType, "Image type does not match the file"}
		}
	}

	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil || "image/" + format != kind || cfg.Width <= 0 || cfg.Height <= 0 {
		return postImage{}, badInput("Invalid image header")
	}
	if cfg.Width > maxPixels / cfg.Height {
		return postImage{}, tooLarge("Each image must be at most 16 megapixels")
	}

	img, err := imaging.Decode(bytes.NewReader(raw), imaging.AutoOrientation(true))
	if err != nil {
		return postImage{}, badInput("Damaged image")
	}

	var out imageBuffer
	if kind == "image/jpeg" {
		err = jpeg.Encode(&out, img, &jpeg.Options{Quality: 90})
	} else {
		err = png.Encode(&out, img)
	}

	if out.overflow {
		return postImage{}, tooLarge("Processed image exceeds 5 MiB")
	}
	if err != nil {
		return postImage{}, badInput("Could not process image")
	}
	return postImage{mediaType: kind, data: out.buf.Bytes()}, nil
}