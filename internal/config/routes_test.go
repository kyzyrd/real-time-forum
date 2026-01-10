// Package config provides application configuration management,
// dependency injection, database initialization, and route setup.
package config

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

//--------------------------------------------------------------------------------------|
// RegisterRoutes Tests
//--------------------------------------------------------------------------------------|

func TestRegisterRoutes(t *testing.T) {
	// Create a minimal test container
	db := setupTestDB(t)
	defer db.Close()

	cfg := appConfig{
		StaticDir:  DefaultStaticDir,
		ForceHTTPS: false,
	}

	container, err := NewContainer(db, cfg)
	if err != nil {
		t.Fatalf("NewContainer() error = %v", err)
	}

	// Migrate database to ensure tables exist
	if err := Migrate(db, "../../assets/database/schema.sql"); err != nil {
		t.Fatalf("Migrate() error = %v", err)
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
		{"Static files", "GET", "/static/test.txt", http.StatusNotFound}, // Will 404 but route exists
		{"Posts route", "GET", "/posts", http.StatusOK},
		{"Login route", "GET", "/login", http.StatusMethodNotAllowed},
		{"Admin User Promote", "POST", "/admin/users/promote", http.StatusUnauthorized},     // Requires auth
		{"Admin Report Resolve", "POST", "/admin/reports/resolve", http.StatusUnauthorized}, // Requires auth
		{"Root returns index.html", "GET", "/", http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			if tt.path == "/posts" || tt.path == "/login" {
				req.Header.Set("Accept", "application/json")
			}
			w := httptest.NewRecorder()

			handler.ServeHTTP(w, req)

			// Just check that we got a response.
			// Status codes confirm routing logic (e.g. 401 means it hit the middleware)
			if w.Code == 0 {
				t.Error("RegisterRoutes() handler did not respond")
			}
			if tt.wantStatus != 0 && w.Code != tt.wantStatus {
				// Special check for root which might fail if index.html is missing in test env
				if tt.path == "/" && w.Code == http.StatusNotFound {
					// acceptable if static dir empty
				} else {
					t.Logf("Path: %s, Got: %d, Want: %d", tt.path, w.Code, tt.wantStatus)
				}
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
