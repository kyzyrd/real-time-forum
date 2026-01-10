// Package middleware provides HTTP middleware functions for authentication,
// authorization, rate limiting, security headers, and request validation.
package middleware

import (
	"forum/internal/models"
	"forum/internal/web"
	"net/http"
)

//--------------------------------------------------------------------------------------|

// RequireLogin ensures that the request is made by an authenticated user.
// If the user is not logged in, it returns a 401 Unauthorized response.
func RequireLogin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		identity := models.GetIdentity(r.Context())
		if identity.ID == 0 {
			web.JSONResponse(w, http.StatusUnauthorized, map[string]string{"error": "Unauthorized"})
			return
		}
		next.ServeHTTP(w, r)
	}
}
