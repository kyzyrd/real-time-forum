// Package web provides HTTP utilities including template rendering,
// error handling, image upload processing, and request parsing.
package web

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"forum/internal/models"
	"forum/internal/utils"
	"forum/internal/validator"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

//--------------------------------------------------------------------------------------|

const (
	defaultStaticDir = "./assets/static/"
)

var (
	UploadDir       = "./assets/static/uploads"
	UploadURLPrefix = "/static/uploads/"
)

const (
	DefaultLimit = 10
	MaxLimit     = 100

	MaxImageSize = 20 * 1024 * 1024

	// Path segments for ID extraction
	SegmentPost         = 2 // /posts/{id}
	SegmentPostEdit     = 3 // /posts/edit/{id}
	SegmentComment      = 2 // /comments/{id}
	SegmentNotification = 2 // /notifications/{id}
)

//--------------------------------------------------------------------------------------|

type StatusError struct {
	Code int
	Err  error
}

func (se StatusError) Error() string {
	return se.Err.Error()
}

//--------------------------------------------------------------------------------------|

type AppHandler func(http.ResponseWriter, *http.Request) error

func NewAppHandler(h AppHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			var se StatusError
			if errors.As(err, &se) {
				if r.Header.Get("Accept") == "application/json" {
					JSONResponse(w, se.Code, map[string]string{"error": se.Err.Error()})
					return
				}

				if se.Code >= 500 {
					InternalServerError(w, r, se.Err)
				} else {
					// Render error page for client errors too
					renderStaticError(w, se.Code, se.Err.Error())
				}
				return
			}

			if errors.Is(err, sql.ErrNoRows) ||
				errors.Is(err, models.ErrPostNotFound) ||
				errors.Is(err, models.ErrCommentNotFound) {
				if r.Header.Get("Accept") == "application/json" {
					JSONResponse(w, http.StatusNotFound, map[string]string{"error": "Not found"})
					return
				}
				NotFound(w, r)
				return
			}

			if r.Header.Get("Accept") == "application/json" {
				JSONResponse(w, http.StatusInternalServerError, map[string]string{"error": "Internal server error"})
				return
			}
			InternalServerError(w, r, err)
		}
	}
}

//--------------------------------------------------------------------------------------|

func JSONResponse(w http.ResponseWriter, code int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(data)
}

//--------------------------------------------------------------------------------------|

func FileServer(dir string) http.Handler {
	if dir == "" {
		dir = defaultStaticDir
	}
	return http.FileServer(http.Dir(dir))
}

//--------------------------------------------------------------------------------------|

func InternalServerError(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("[server error] %s %s: %v", r.Method, r.URL.Path, err)
	renderStaticError(w, http.StatusInternalServerError, "Internal Server Error")
}

//--------------------------------------------------------------------------------------|

func NotFound(w http.ResponseWriter, r *http.Request) {
	log.Printf("[client error] %s %s: 404 Not Found", r.Method, r.URL.Path)
	w.WriteHeader(http.StatusNotFound)
	http.ServeFile(w, r, filepath.Join(defaultStaticDir, "index.html"))
}

func renderStaticError(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(code)
	fmt.Fprintf(w, "Error %d: %s", code, message)
}

//--------------------------------------------------------------------------------------|

func GetLimitOffset(r *http.Request) (int, int) {
	limit, _ := utils.ParseInt(r.URL.Query().Get("limit"))

	if limit <= 0 {
		limit = DefaultLimit
	}
	if limit > MaxLimit {
		limit = MaxLimit
	}

	offset, _ := utils.ParseInt(r.URL.Query().Get("offset"))

	if offset < 0 {
		offset = 0
	}

	return limit, offset
}

//--------------------------------------------------------------------------------------|

func ExtractIDFromPath(path string, segmentIndex int) (int, error) {
	parts := strings.Split(path, "/")
	if len(parts) <= segmentIndex {
		return 0, errors.New("invalid URL structure")
	}

	id, err := utils.ParseInt(parts[segmentIndex])
	if err != nil {
		return 0, fmt.Errorf("invalid ID: %w", err)
	}

	if id == 0 {
		return 0, errors.New("invalid ID: cannot be zero")
	}

	return id, nil
}

//--------------------------------------------------------------------------------------|

// HandleImageUpload processes image file uploads with validation and storage.
// Validates file size (max 20MB) and format (jpg, jpeg, png, gif).
// Saves the image to the uploads directory with a unique filename.
// Returns the URL path to the uploaded image or an error.
func HandleImageUpload(r *http.Request, userID int) (string, error) {
	file, header, err := r.FormFile("image")
	if err != nil {
		if errors.Is(err, http.ErrNotMultipart) {
			return "", http.ErrMissingFile
		}
		return "", err
	}
	defer file.Close()

	if header.Size > MaxImageSize {
		return "", validator.ErrImageTooBig
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".gif" {
		return "", validator.ErrInvalidImageFormat
	}

	// Read first 512 bytes to detect content type
	buff := make([]byte, 512)
	if _, err := file.Read(buff); err != nil {
		return "", fmt.Errorf("failed to read file header: %w", err)
	}
	// Seek back to beginning of file
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return "", fmt.Errorf("failed to seek file: %w", err)
	}

	contentType := http.DetectContentType(buff)
	if !strings.HasPrefix(contentType, "image/") {
		return "", validator.ErrInvalidImageFormat
	}

	if _, err := os.Stat(UploadDir); os.IsNotExist(err) {
		if err := os.MkdirAll(UploadDir, 0755); err != nil {
			return "", fmt.Errorf("failed to create upload directory: %w", err)
		}
	}

	filename := fmt.Sprintf("%d_%s%s", userID, uuid.New().String(), ext)
	filePath := filepath.Join(UploadDir, filename)

	dst, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		return "", fmt.Errorf("failed to save file: %w", err)
	}

	return UploadURLPrefix + filename, nil
}
