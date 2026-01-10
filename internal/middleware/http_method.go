// Package middleware provides HTTP middleware functions for authentication,
// authorization, rate limiting, security headers, and request validation.
package middleware

import (
	"net/http"
)

//--------------------------------------------------------------------------------------|

// RequireMethod returns a middleware that only allows requests with the specified HTTP method.
func RequireMethod(method string) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.Method != method {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusMethodNotAllowed)
				w.Write([]byte(`{"error": "Method not allowed"}`))
				return
			}
			next(w, r)
		}
	}
}

//--------------------------------------------------------------------------------------|

// RequirePOST ensures that the request method is POST.
func RequirePOST(next http.HandlerFunc) http.HandlerFunc {
	return RequireMethod(http.MethodPost)(next)
}

//--------------------------------------------------------------------------------------|

// RequireGET ensures that the request method is GET.
func RequireGET(next http.HandlerFunc) http.HandlerFunc {
	return RequireMethod(http.MethodGet)(next)
}
