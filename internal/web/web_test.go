package web

import (
	"database/sql"
	"errors"
	"forum/internal/models"
	"forum/internal/validator"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

//--------------------------------------------------------------------------------------|

func TestExtractIDFromPath(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		index   int
		want    int
		wantErr bool
	}{
		{"Valid ID at index 2", "/posts/123", 2, 123, false},
		{"Valid ID at index 3", "/posts/edit/456", 3, 456, false},
		{"Invalid ID (string)", "/posts/abc", 2, 0, true},
		{"Index out of bounds", "/posts", 2, 0, true},
		{"Empty path", "", 2, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ExtractIDFromPath(tt.path, tt.index)
			if (err != nil) != tt.wantErr {
				t.Errorf("ExtractIDFromPath() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("ExtractIDFromPath() = %v, want %v", got, tt.want)
			}
		})
	}
}

//--------------------------------------------------------------------------------------|

func TestGetLimitOffset(t *testing.T) {
	tests := []struct {
		name       string
		url        string
		wantLimit  int
		wantOffset int
	}{
		{"Defaults", "/posts", DefaultLimit, 0},
		{"Custom valid values", "/posts?limit=25&offset=50", 25, 50},
		{"Max limit enforcement", "/posts?limit=200", MaxLimit, 0},
		{"Invalid values (negative)", "/posts?limit=-1&offset=-10", DefaultLimit, 0},
		{"Non-numeric values", "/posts?limit=abc&offset=xyz", DefaultLimit, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", tt.url, nil)
			limit, offset := GetLimitOffset(req)
			if limit != tt.wantLimit {
				t.Errorf("GetLimitOffset() limit = %v, want %v", limit, tt.wantLimit)
			}
			if offset != tt.wantOffset {
				t.Errorf("GetLimitOffset() offset = %v, want %v", offset, tt.wantOffset)
			}
		})
	}
}

//--------------------------------------------------------------------------------------|

func TestNewAppHandler(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{"Success", nil, http.StatusOK},
		{"StatusError", StatusError{Code: http.StatusForbidden, Err: errors.New("forbidden")}, http.StatusForbidden},
		{"NotFound sql.ErrNoRows", sql.ErrNoRows, http.StatusNotFound},
		{"NotFound models.ErrPostNotFound", models.ErrPostNotFound, http.StatusNotFound},
		{"InternalServerError", errors.New("something went wrong"), http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := func(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {
				return tt.err
			}

			wrapped := NewAppHandler(h)
			req := httptest.NewRequest("GET", "/", nil)
			w := httptest.NewRecorder()

			wrapped(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("NewAppHandler() status = %v, want %v", w.Code, tt.wantStatus)
			}
		})
	}
}

//--------------------------------------------------------------------------------------|

func TestHandleImageUpload(t *testing.T) {
	tempDir, _ := os.MkdirTemp("", "uploads_test")
	defer os.RemoveAll(tempDir)

	oldUploadDir := UploadDir
	UploadDir = tempDir
	defer func() { UploadDir = oldUploadDir }()

	t.Run("No Multipart", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/upload", nil)
		_, err := HandleImageUpload(req, 1)
		if !errors.Is(err, http.ErrMissingFile) {
			t.Errorf("Expected http.ErrMissingFile, got %v", err)
		}
	})

	t.Run("Valid Upload", func(t *testing.T) {
		body := &strings.Builder{}
		writer := multipart.NewWriter(body)
		part, _ := writer.CreateFormFile("image", "test.jpg")
		// Minimal JPEG header to pass http.DetectContentType
		part.Write([]byte("\xff\xd8\xff\xe0\x00\x10JFIF\x00\x01\x01\x01fake image data"))
		writer.Close()

		req := httptest.NewRequest("POST", "/upload", strings.NewReader(body.String()))
		req.Header.Set("Content-Type", writer.FormDataContentType())

		url, err := HandleImageUpload(req, 1)
		if err != nil {
			t.Fatalf("HandleImageUpload() error = %v", err)
		}
		if !strings.HasPrefix(url, UploadURLPrefix) {
			t.Errorf("URL = %s, want prefix %s", url, UploadURLPrefix)
		}

		// Check if file exists
		fileName := strings.TrimPrefix(url, UploadURLPrefix)
		if _, err := os.Stat(filepath.Join(tempDir, fileName)); os.IsNotExist(err) {
			t.Errorf("File %s was not created", fileName)
		}
	})

	t.Run("Too Large", func(t *testing.T) {
		body := &strings.Builder{}
		writer := multipart.NewWriter(body)
		part, _ := writer.CreateFormFile("image", "large.png")
		part.Write(make([]byte, 21*1024*1024)) // max is 20MB
		writer.Close()

		req := httptest.NewRequest("POST", "/upload", strings.NewReader(body.String()))
		req.Header.Set("Content-Type", writer.FormDataContentType())

		_, err := HandleImageUpload(req, 1)
		if err == nil || !errors.Is(err, validator.ErrImageTooBig) {
			t.Errorf("Expected ErrImageTooBig, got %v", err)
		}
	})

	t.Run("Invalid Format", func(t *testing.T) {
		body := &strings.Builder{}
		writer := multipart.NewWriter(body)
		part, _ := writer.CreateFormFile("image", "test.txt")
		part.Write([]byte("not an image"))
		writer.Close()

		req := httptest.NewRequest("POST", "/upload", strings.NewReader(body.String()))
		req.Header.Set("Content-Type", writer.FormDataContentType())

		_, err := HandleImageUpload(req, 1)
		if err == nil || !errors.Is(err, validator.ErrInvalidImageFormat) {
			t.Errorf("Expected ErrInvalidImageFormat, got %v", err)
		}
	})
}

//--------------------------------------------------------------------------------------|
// Decorator Tests
//--------------------------------------------------------------------------------------|

func TestOnlyMethod(t *testing.T) {
	handler := func(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("success"))
		return nil
	}

	t.Run("Allowed Method", func(t *testing.T) {
		wrapped := OnlyMethod(http.MethodPost, handler)
		req := httptest.NewRequest(http.MethodPost, "/test", nil)
		w := httptest.NewRecorder()

		err := wrapped(w, req, &models.UserIdentity{})
		if err != nil {
			t.Errorf("OnlyMethod() error = %v, want nil", err)
		}
		if w.Code != http.StatusOK {
			t.Errorf("OnlyMethod() status = %v, want %v", w.Code, http.StatusOK)
		}
	})

	t.Run("Disallowed Method", func(t *testing.T) {
		wrapped := OnlyMethod(http.MethodPost, handler)
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		w := httptest.NewRecorder()

		err := wrapped(w, req, &models.UserIdentity{})
		if err == nil {
			t.Error("OnlyMethod() error = nil, want error")
		}

		var se StatusError
		if !errors.As(err, &se) {
			t.Errorf("OnlyMethod() error type = %T, want StatusError", err)
		}
		if se.Code != http.StatusMethodNotAllowed {
			t.Errorf("OnlyMethod() status code = %v, want %v", se.Code, http.StatusMethodNotAllowed)
		}
	})
}

//--------------------------------------------------------------------------------------|

func TestFileServer(t *testing.T) {
	t.Run("Valid Directory", func(t *testing.T) {
		tempDir := t.TempDir()
		testFile := filepath.Join(tempDir, "test.txt")
		if err := os.WriteFile(testFile, []byte("test content"), 0644); err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}

		handler := FileServer(tempDir)
		if handler == nil {
			t.Fatal("FileServer() = nil, want non-nil")
		}

		req := httptest.NewRequest(http.MethodGet, "/test.txt", nil)
		w := httptest.NewRecorder()

		handler.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("FileServer() status = %v, want %v", w.Code, http.StatusOK)
		}
		if w.Body.String() != "test content" {
			t.Errorf("FileServer() body = %q, want %q", w.Body.String(), "test content")
		}
	})

	t.Run("Empty Directory Uses Default", func(t *testing.T) {
		handler := FileServer("")
		if handler == nil {
			t.Fatal("FileServer() = nil, want non-nil")
		}
	})
}

//--------------------------------------------------------------------------------------|

func TestStatusError(t *testing.T) {
	err := StatusError{
		Code: http.StatusNotFound,
		Err:  errors.New("not found"),
	}

	if err.Error() != "not found" {
		t.Errorf("StatusError.Error() = %q, want %q", err.Error(), "not found")
	}
}
