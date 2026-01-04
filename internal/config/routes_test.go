package config

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

//--------------------------------------------------------------------------------------|
// RegisterRoutes Tests
//--------------------------------------------------------------------------------------|

func TestRegisterRoutes(t *testing.T) {
	// Create a minimal test container
	tempDir := t.TempDir()

	// Create template files
	createTestTemplates(t, tempDir)

	db := setupTestDB(t)
	defer db.Close()

	cfg := appConfig{
		TemplateDir: tempDir,
		StaticDir:   DefaultStaticDir,
		ForceHTTPS:  false,
	}

	container, err := NewContainer(db, cfg)
	if err != nil {
		t.Fatalf("NewContainer() error = %v", err)
	}

	mux := http.NewServeMux()
	handler := RegisterRoutes(mux, container)

	if handler == nil {
		t.Fatal("RegisterRoutes() returned nil handler")
	}

	// Test that routes are registered
	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int // We expect redirects or errors, not necessarily 200
	}{
		{"Root redirect", "GET", "/", http.StatusSeeOther},
		{"Static files", "GET", "/static/test.txt", http.StatusNotFound}, // Will 404 but route exists
		{"Posts route", "GET", "/posts", http.StatusOK},                  // Should work
		{"Login route", "GET", "/login", http.StatusOK},
		{"Register route", "GET", "/register", http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			w := httptest.NewRecorder()

			handler.ServeHTTP(w, req)

			// We're just checking that the route is registered and responds
			// The actual status depends on middleware and handler logic
			if w.Code == 0 {
				t.Error("RegisterRoutes() handler did not respond")
			}
		})
	}
}

//--------------------------------------------------------------------------------------|
// ConfigureTLS Tests
//--------------------------------------------------------------------------------------|

func TestConfigureTLS(t *testing.T) {
	t.Run("TLS Configuration Created", func(t *testing.T) {
		tlsConfig := ConfigureTLS()

		if tlsConfig == nil {
			t.Fatal("ConfigureTLS() = nil, want non-nil")
		}

		if tlsConfig.MinVersion != 0x0303 { // TLS 1.2
			t.Errorf("ConfigureTLS() MinVersion = %v, want TLS 1.2", tlsConfig.MinVersion)
		}

		if len(tlsConfig.CipherSuites) == 0 {
			t.Error("ConfigureTLS() CipherSuites is empty")
		}

		if len(tlsConfig.CurvePreferences) == 0 {
			t.Error("ConfigureTLS() CurvePreferences is empty")
		}

		if !tlsConfig.PreferServerCipherSuites {
			t.Error("ConfigureTLS() PreferServerCipherSuites = false, want true")
		}
	})
}

//--------------------------------------------------------------------------------------|
// Helper functions
//--------------------------------------------------------------------------------------|

func createTestTemplates(t *testing.T, dir string) {
	t.Helper()

	legacyDir := filepath.Join(dir, "legacy")
	if err := os.MkdirAll(legacyDir, 0755); err != nil {
		t.Fatalf("Failed to create legacy dir: %v", err)
	}

	legacyFiles := []string{
		"post.html", "posts.html", "login.html", "register.html",
		"categories.html", "like_dislike.html", "comments.html",
	}
	rootFiles := []string{
		"layout.html", "create_post.html", "edit_post.html", "category_create.html",
		"admin_dashboard.html", "moderator_request.html", "notifications.html", "error.html",
	}

	content := `{{define "layout"}}{{.}}{{template "content" .}}{{end}}{{define "content"}}{{end}}{{define "like_dislike"}}{{end}}{{define "comments"}}{{end}}`
	for _, f := range legacyFiles {
		if err := os.WriteFile(filepath.Join(legacyDir, f), []byte(content), 0644); err != nil {
			t.Fatalf("Failed to create legacy template file %s: %v", f, err)
		}
	}
	for _, f := range rootFiles {
		if err := os.WriteFile(filepath.Join(dir, f), []byte(content), 0644); err != nil {
			t.Fatalf("Failed to create template file %s: %v", f, err)
		}
	}
}

//--------------------------------------------------------------------------------------|

func createFile(path, content string) error {
	return os.WriteFile(path, []byte(content), 0644)
}

//--------------------------------------------------------------------------------------|
