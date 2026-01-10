// Package web provides HTTP utilities including template rendering,
// error handling, image upload processing, and request parsing.
package web

import (
	"database/sql"
	"errors"
	"forum/internal/models"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

//--------------------------------------------------------------------------------------|

// TestExtractIDFromPath verifies the ID extraction utility logic, checking
// that it correctly parses IDs from specified path segments and handles invalid formats.
func TestExtractIDFromPath(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		index   int
		want    int
		wantErr bool
	}{
		{"Valid ID at index 1", "/posts/123", 1, 123, false},
		{"Valid ID at index 2", "/posts/edit/456", 2, 456, false},
		{"Invalid ID (string)", "/posts/abc", 2, 0, true},
		{"Index out of bounds", "/posts", 1, 0, true},
		{"Empty path", "", 1, 0, true},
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

// TestGetLimitOffset verifies pagination parameter parsing, ensuring
// defaults are reinforced and maximum limits are respected.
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

// TestNewAppHandler checks if the application handler wrapper correctly
// processes the request and converts returned errors into HTTP responses.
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

//--------------------------------------------------------------------------------------|
// Decorator Tests
//--------------------------------------------------------------------------------------|

// TestOnlyMethod ensures that the method restriction decorator allows valid methods
// and blocks invalid ones with a Method Not Allowed status.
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

// TestFileServer verifies that the file server handler correctly serving static files,
// including handling directory defaults and basic file reads.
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

// TestStatusError checks the error interface implementation for StatusError.
func TestStatusError(t *testing.T) {
	err := StatusError{
		Code: http.StatusNotFound,
		Err:  errors.New("not found"),
	}

	if err.Error() != "not found" {
		t.Errorf("StatusError.Error() = %q, want %q", err.Error(), "not found")
	}
}

//--------------------------------------------------------------------------------------|

// TestJSONResponse ensures that the function correctly sets the content type header
// and encodes the provided data into JSON format.
func TestJSONResponse(t *testing.T) {
	w := httptest.NewRecorder()
	JSONResponse(w, http.StatusCreated, map[string]any{"foo": "bar"})

	if w.Code != http.StatusCreated {
		t.Errorf("JSONResponse() status = %v, want %v", w.Code, http.StatusCreated)
	}
	if w.Header().Get("Content-Type") != "application/json" {
		t.Errorf("JSONResponse() Content-Type = %v, want application/json", w.Header().Get("Content-Type"))
	}
	if !strings.Contains(w.Body.String(), `"foo":"bar"`) {
		t.Errorf("JSONResponse() body = %v, want foo:bar", w.Body.String())
	}
}

//--------------------------------------------------------------------------------------|

// TestSPAOrAPI verifies behavior for distinguishing between API requests and SPA navigation,
// ensuring that browser navigation requests receive the SPA shell.
func TestSPAOrAPI(t *testing.T) {
	// Create a dummy index.html in a temp dir
	tempDir := t.TempDir()
	indexPath := filepath.Join(tempDir, "index.html")
	os.WriteFile(indexPath, []byte("spa shell"), 0644)

	oldStaticDir := defaultStaticDir
	defaultStaticDir = tempDir
	defer func() { defaultStaticDir = oldStaticDir }()

	handler := func(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {
		w.Header().Set("X-Handler", "true")
		return nil
	}
	wrapped := SPAOrAPI(handler)

	t.Run("Browser Navigation (GET, no JSON Accept)", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/some-page", nil)
		w := httptest.NewRecorder()
		err := wrapped(w, req, nil)
		if err != nil {
			t.Fatal(err)
		}
		if w.Body.String() != "spa shell" {
			t.Errorf("SPAOrAPI() body = %v, want 'spa shell'", w.Body.String())
		}
		if w.Header().Get("X-Handler") != "" {
			t.Error("Handler should NOT have been called")
		}
	})

	t.Run("API Request (GET, JSON Accept)", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/some-page", nil)
		req.Header.Set("Accept", "application/json")
		w := httptest.NewRecorder()
		err := wrapped(w, req, nil)
		if err != nil {
			t.Fatal(err)
		}
		if w.Header().Get("X-Handler") != "true" {
			t.Error("Handler SHOULD have been called")
		}
	})

	t.Run("API POST Request", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/some-page", nil)
		w := httptest.NewRecorder()
		err := wrapped(w, req, nil)
		if err != nil {
			t.Fatal(err)
		}
		if w.Header().Get("X-Handler") != "true" {
			t.Error("Handler SHOULD have been called (not a GET)")
		}
	})
}

//--------------------------------------------------------------------------------------|

// TestHandleError checks the centralized error handling logic, ensuring correct JSON
// error responses for API clients and static HTML errors for browsers.
func TestHandleError(t *testing.T) {
	t.Run("JSON API Error", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("Accept", "application/json")
		w := httptest.NewRecorder()
		HandleError(w, req, StatusError{Code: http.StatusBadRequest, Err: errors.New("bad request")})

		if w.Code != http.StatusBadRequest {
			t.Errorf("HandleError() status = %v, want %v", w.Code, http.StatusBadRequest)
		}
		if !strings.Contains(w.Body.String(), `"error":"bad request"`) {
			t.Errorf("HandleError() body = %v, want error:bad request", w.Body.String())
		}
	})

	t.Run("JSON Internal Error", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("Accept", "application/json")
		w := httptest.NewRecorder()
		HandleError(w, req, errors.New("secret db error"))

		if w.Code != http.StatusInternalServerError {
			t.Errorf("HandleError() status = %v, want %v", w.Code, http.StatusInternalServerError)
		}
		if strings.Contains(w.Body.String(), "secret db error") {
			t.Error("Internal error should NOT be leaked in JSON")
		}
		if !strings.Contains(w.Body.String(), "Internal server error") {
			t.Errorf("HandleError() body = %v, want 'Internal server error'", w.Body.String())
		}
	})

	t.Run("Static Error Page", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/", nil)
		w := httptest.NewRecorder()
		HandleError(w, req, StatusError{Code: http.StatusTeapot, Err: errors.New("i am a teapot")})

		if w.Code != http.StatusTeapot {
			t.Errorf("HandleError() status = %v, want %v", w.Code, http.StatusTeapot)
		}
		if !strings.Contains(w.Body.String(), "Error 418") {
			t.Errorf("HandleError() body = %v, want Error 418", w.Body.String())
		}
	})
}
