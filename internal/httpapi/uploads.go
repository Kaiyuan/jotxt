package httpapi

import (
	"errors"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"jotxt/internal/secure"
)

const (
	uploadImageMax      = 8 << 20
	attachmentUploadMax = 32 << 20
)

var allowedUploadTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
	"image/gif":  ".gif",
}

// inlineMediaTypes is the allowlist of stored extensions served inline from
// /media/. Everything else is forced to download as an opaque attachment so a
// local HTML, SVG, or script file can never run on the JotXT origin.
var inlineMediaTypes = map[string]string{
	".jpg":      "image/jpeg",
	".jpeg":     "image/jpeg",
	".png":      "image/png",
	".webp":     "image/webp",
	".gif":      "image/gif",
	".bmp":      "image/bmp",
	".avif":     "image/avif",
	".mp4":      "video/mp4",
	".m4v":      "video/mp4",
	".webm":     "video/webm",
	".mov":      "video/quicktime",
	".ogv":      "video/ogg",
	".mp3":      "audio/mpeg",
	".m4a":      "audio/mp4",
	".wav":      "audio/wav",
	".flac":     "audio/flac",
	".aac":      "audio/aac",
	".opus":     "audio/opus",
	".oga":      "audio/ogg",
	".ogg":      "audio/ogg",
	".weba":     "audio/webm",
	".pdf":      "application/pdf",
	".txt":      "text/plain; charset=utf-8",
	".md":       "text/plain; charset=utf-8",
	".markdown": "text/plain; charset=utf-8",
	".csv":      "text/plain; charset=utf-8",
	".tsv":      "text/plain; charset=utf-8",
	".json":     "text/plain; charset=utf-8",
	".log":      "text/plain; charset=utf-8",
	".yaml":     "text/plain; charset=utf-8",
	".yml":      "text/plain; charset=utf-8",
}

// Sniffed content types that map to a canonical stored extension. Text and
// opaque binary files keep their sanitized original extension instead.
var attachmentContentExt = map[string]string{
	"image/jpeg":      "jpg",
	"image/png":       "png",
	"image/webp":      "webp",
	"image/gif":       "gif",
	"image/bmp":       "bmp",
	"video/mp4":       "mp4",
	"video/webm":      "webm",
	"video/quicktime": "mov",
	"video/ogg":       "ogv",
	"application/ogg": "ogv",
	"application/pdf": "pdf",
	"audio/mpeg":      "mp3",
	"audio/wav":       "wav",
	"audio/x-wav":     "wav",
	"audio/flac":      "flac",
	"audio/aac":       "aac",
	"audio/mp4":       "m4a",
	"audio/ogg":       "oga",
	"audio/webm":      "weba",
	"audio/opus":      "opus",
}

func cleanUploadFilename(raw string) string {
	name := strings.ReplaceAll(raw, "\\", "/")
	name = path.Base(name)
	name = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, name)
	name = strings.TrimSpace(name)
	name = strings.Trim(name, ".")
	if name == "" || name == "/" {
		return "file"
	}
	if runes := []rune(name); len(runes) > 180 {
		name = string(runes[:180])
	}
	return name
}

func cleanUploadExt(filename string) string {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(filename), "."))
	if len(ext) < 1 || len(ext) > 10 {
		return ""
	}
	for _, r := range ext {
		if !((r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')) {
			return ""
		}
	}
	return ext
}

func mediaContentType(name string) (string, bool) {
	ext := strings.ToLower(path.Ext(name))
	if contentType, ok := inlineMediaTypes[ext]; ok {
		return contentType, true
	}
	return "application/octet-stream", false
}

func attachmentStoredExt(filename, contentType string) string {
	original := cleanUploadExt(filename)
	if canonical, ok := attachmentContentExt[contentType]; ok {
		if contentType == "application/ogg" &&
			(original == "ogg" || original == "oga" || original == "opus") {
			return original
		}
		return canonical
	}
	if original != "" {
		return original
	}
	return "bin"
}

func (a *API) attachmentUpload(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	r.Body = http.MaxBytesReader(w, r.Body, attachmentUploadMax+(1<<20))
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			a.fail(w, http.StatusRequestEntityTooLarge, "File is too large (maximum 32 MB)")
			return
		}
		a.fail(w, http.StatusBadRequest, "Upload is too large or invalid")
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		a.fail(w, http.StatusBadRequest, "A file is required")
		return
	}
	defer file.Close()
	filename := cleanUploadFilename(header.Filename)
	head := make([]byte, 512)
	n, err := io.ReadFull(file, head)
	if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
		a.fail(w, http.StatusBadRequest, "Could not read upload")
		return
	}
	if n == 0 {
		a.fail(w, http.StatusBadRequest, "The file is empty")
		return
	}
	head = head[:n]
	contentType := http.DetectContentType(head)
	ext := attachmentStoredExt(filename, contentType)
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
	name := token + "." + ext
	fullPath := filepath.Join(dir, name)
	dst, err := os.OpenFile(fullPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640)
	if err != nil {
		a.internal(w, err)
		return
	}
	written, copyErr := io.Copy(dst, io.LimitReader(file, attachmentUploadMax+1))
	closeErr := dst.Close()
	if copyErr != nil {
		_ = os.Remove(fullPath)
		a.internal(w, copyErr)
		return
	}
	if closeErr != nil {
		_ = os.Remove(fullPath)
		a.internal(w, closeErr)
		return
	}
	if written > attachmentUploadMax {
		_ = os.Remove(fullPath)
		a.fail(w, http.StatusRequestEntityTooLarge, "File is too large (maximum 32 MB)")
		return
	}
	url := "/media/" + u.ID + "/" + name
	servedType, _ := mediaContentType(name)
	a.audit(r, u, "attachment.create", name, filename)
	a.json(w, http.StatusCreated, map[string]any{
		"url": url, "name": name, "size": written,
		"filename": filename, "contentType": servedType,
	})
}

// allowedMediaTypes is used by the extension when it saves images and videos
// from a clipped page into the workspace. Cover uploads stay image-only.
var allowedMediaTypes = map[string]string{
	"image/jpeg":      ".jpg",
	"image/png":       ".png",
	"image/webp":      ".webp",
	"image/gif":       ".gif",
	"video/mp4":       ".mp4",
	"video/webm":      ".webm",
	"video/quicktime": ".mov",
	"video/ogg":       ".ogv",
	"application/ogg": ".ogv",
}

func (a *API) extensionMedia(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	r.Body = http.MaxBytesReader(w, r.Body, 32<<20)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		a.fail(w, http.StatusBadRequest, "Media is too large or invalid")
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
		a.fail(w, http.StatusBadRequest, "Could not read media")
		return
	}
	head = head[:n]
	contentType := http.DetectContentType(head)
	ext, ok := allowedMediaTypes[contentType]
	if !ok {
		a.fail(w, http.StatusUnsupportedMediaType, "Only images and common video files are allowed")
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
	written, err := io.Copy(dst, io.LimitReader(file, 32<<20))
	if err != nil {
		_ = os.Remove(dst.Name())
		a.internal(w, err)
		return
	}
	url := "/media/" + u.ID + "/" + name
	a.audit(r, u, "extension.media", name, header.Filename)
	a.json(w, http.StatusCreated, map[string]any{
		"url": url, "name": name, "size": written, "contentType": contentType,
	})
}

func (a *API) upload(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	r.Body = http.MaxBytesReader(w, r.Body, uploadImageMax)
	if err := r.ParseMultipartForm(uploadImageMax); err != nil {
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
	written, err := io.Copy(dst, io.LimitReader(file, uploadImageMax))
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
		contentType, inline := mediaContentType(r.URL.Path)
		w.Header().Set("Content-Type", contentType)
		if !inline {
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("Content-Disposition", "attachment")
		}
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		fileServer.ServeHTTP(w, r)
	})
}
