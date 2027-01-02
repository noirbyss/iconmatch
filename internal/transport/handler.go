package transport

import (
	"errors"
	"io"
	"net/http"
	"strings"
)

var allowed = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/webp": true,
}

// API CONTRACT:
// text: *text request*
// image: *image.{jpeg, png, webp}*
func (s *Server) handler(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, s.cfg.MaxBodySize)

	if err := r.ParseMultipartForm(1 << 20); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			http.Error(w, "request too large", http.StatusRequestEntityTooLarge)
			return
		}

		http.Error(w, "invalid multipart form", http.StatusBadRequest)
		return
	}
	defer r.MultipartForm.RemoveAll()

	textRequest := strings.TrimSpace(r.PostFormValue("text"))
	if textRequest == "" {
		http.Error(w, "text is required", http.StatusBadRequest)
		return
	}

	file, _, err := r.FormFile("image")
	if err != nil {
		http.Error(w, "image is required", http.StatusBadRequest)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "cannot read image", http.StatusInternalServerError)
		return
	}

	contentType := http.DetectContentType(data)
	if !allowed[contentType] {
		http.Error(w, "unsupported image", http.StatusBadRequest)
		return
	}

}
