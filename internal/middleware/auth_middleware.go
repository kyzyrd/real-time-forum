package middleware

import (
	"forum/internal/models"
	"forum/internal/web"
	"net/http"
)

//--------------------------------------------------------------------------------------|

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
