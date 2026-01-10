// Package middleware provides HTTP middleware functions for authentication,
// authorization, rate limiting, security headers, and request validation.
package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

//--------------------------------------------------------------------------------------|

func TestSecurityHeaders(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()

	SecurityHeaders(handler).ServeHTTP(w, r)

	headers := []struct {
		key   string
		value string
	}{
		{"X-Frame-Options", "DENY"},
		{"X-Content-Type-Options", "nosniff"},
		{"X-XSS-Protection", "1; mode=block"},
		{"Strict-Transport-Security", "max-age=31536000; includeSubDomains"},
		{"Referrer-Policy", "strict-origin-when-cross-origin"},
	}

	for _, h := range headers {
		if val := w.Header().Get(h.key); val != h.value {
			t.Errorf("SecurityHeaders() %s = %s, want %s", h.key, val, h.value)
		}
	}

	if val := w.Header().Get("Content-Security-Policy"); val == "" {
		t.Error("SecurityHeaders() Content-Security-Policy is missing")
	}
}

//--------------------------------------------------------------------------------------|

func TestRecoverPanic(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("test panic")
	})

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()

	RecoverPanic()(handler).ServeHTTP(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("RecoverPanic() status = %d, want %d", w.Code, http.StatusInternalServerError)
	}
}
