package httpapi

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"jotxt/internal/secure"
)

var allowedUploadTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
	"image/gif":  ".gif",
}

func (a *API) upload(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	r.Body = http.MaxBytesReader(w, r.Body, 8<<20)
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		a.fail(w, http.StatusBadRequest, "Upload is too large or invalid")
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		a.fail(w, http.StatusBadRequest, "A file is required")
		return
	}
	defer file.Close()
	head := make([]byte, 512)
	n, err := io.ReadFull(file, head)
	if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
		a.fail(w, http.StatusBadRequest, "Could not read upload")
		return
	}
	head = head[:n]
	contentType := http.DetectContentType(head)
	ext, ok := allowedUploadTypes[contentType]
	if !ok {
		a.fail(w, http.StatusUnsupportedMediaType, "Only JPEG, PNG, WebP, or GIF images are allowed")
		return
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		a.internal(w, err)
		return
	}
	dir := filepath.Join(a.FilesDir, u.ID)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		a.internal(w, err)
		return
	}
	token, err := secure.RandomToken(16)
	if err != nil {
		a.internal(w, err)
		return
	}
	name := token + ext
	dst, err := os.OpenFile(filepath.Join(dir, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640)
	if err != nil {
		a.internal(w, err)
		return
	}
	defer dst.Close()
	written, err := io.Copy(dst, io.LimitReader(file, 8<<20))
	if err != nil {
		_ = os.Remove(dst.Name())
		a.internal(w, err)
		return
	}
	url := "/media/" + u.ID + "/" + name
	a.audit(r, u, "upload.create", name, header.Filename)
	a.json(w, http.StatusCreated, map[string]any{"url": url, "name": name, "size": written})
}

func (a *API) media() http.Handler {
	fileServer := http.StripPrefix("/media/", http.FileServer(http.Dir(a.FilesDir)))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		fileServer.ServeHTTP(w, r)
	})
}
