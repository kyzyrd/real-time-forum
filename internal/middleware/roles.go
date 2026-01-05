package middleware

import (
	"forum/internal/models"
	"forum/internal/web"
	"log"
	"net/http"
)

//--------------------------------------------------------------------------------------|

func RequireRole(allowedRoles ...string) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			identity := models.GetIdentity(r.Context())

			if identity.ID == 0 {
				web.JSONResponse(w, http.StatusUnauthorized, map[string]string{"error": "Unauthorized"})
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
				web.JSONResponse(w, http.StatusForbidden, map[string]string{"error": "Forbidden"})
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
