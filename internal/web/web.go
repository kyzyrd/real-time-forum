// Package web provides HTTP utilities including template rendering,
// error handling, image upload processing, and request parsing.
package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"forum/internal/models"
	"forum/internal/utils"
	"log"
	"net/http"
	"path/filepath"
	"strings"
)

//--------------------------------------------------------------------------------------|

var (
	defaultStaticDir = "./assets/static/"
)

var (
	UploadDir       = "./assets/static/uploads"
	UploadURLPrefix = "/static/uploads/"
)

const (
	// DefaultLimit is the default number of items per page for paginated requests.
	DefaultLimit = 10
	// MaxLimit is the maximum allowed items per page to prevent excessive memory usage.
	MaxLimit = 100

	// MaxImageSize is the maximum allowed size for uploaded images (20MB).
	MaxImageSize = 20 * 1024 * 1024

	// Path segments for ID extraction from relative URLs.
	SegmentPost         = 1 // e.g., /posts/{id} -> segment 1
	SegmentPostEdit     = 2 // e.g., /posts/edit/{id} -> segment 2
	SegmentComment      = 1 // e.g., /comments/{id} -> segment 1
	SegmentNotification = 1 // e.g., /notifications/{id} -> segment 1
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

type AppHandler func(http.ResponseWriter, *http.Request, *models.UserIdentity) error

func NewAppHandler(h AppHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		identity := models.GetIdentity(r.Context())
		if err := h(w, r, identity); err != nil {
			HandleError(w, r, err)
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
	limit := QueryInt(r, "limit", DefaultLimit)
	if limit > MaxLimit {
		limit = MaxLimit
	}
	if limit <= 0 {
		limit = DefaultLimit
	}

	offset := QueryInt(r, "offset", 0)
	if offset < 0 {
		offset = 0
	}

	return limit, offset
}

//--------------------------------------------------------------------------------------|

func ExtractIDFromPath(path string, segmentIndex int) (int, error) {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) <= segmentIndex {
		return 0, errors.New("invalid URL structure")
	}

	id, err := utils.ParseInt(parts[segmentIndex])
	if err != nil || id <= 0 {
		return 0, errors.New("invalid or missing ID in path")
	}

	return id, nil
}
