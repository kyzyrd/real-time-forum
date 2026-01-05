package middleware

import (
	"forum/internal/models"
	"log"
	"net/http"
)

//--------------------------------------------------------------------------------------|

func RequireRole(allowedRoles ...string) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			identity := models.GetIdentity(r.Context())

			if identity.ID == 0 {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				w.Write([]byte(`{"error": "Unauthorized"}`))
				return
			}

			isAllowed := false
			for _, role := range allowedRoles {
				if identity.Role == role {
					isAllowed = true
					break
				}
			}

			if !isAllowed {
				log.Printf("[security] user %d (role %s) attempted to access restricted resource", identity.ID, identity.Role)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusForbidden)
				w.Write([]byte(`{"error": "Forbidden"}`))
				return
			}

			next(w, r)
		}
	}
}

//--------------------------------------------------------------------------------------|

func RequireModerator() func(http.HandlerFunc) http.HandlerFunc {
	return RequireRole(models.RoleModerator, models.RoleAdmin)
}

//--------------------------------------------------------------------------------------|

func RequireAdmin() func(http.HandlerFunc) http.HandlerFunc {
	return RequireRole(models.RoleAdmin)
}
