package middleware

import (
	"context"
	"errors"
	"forum/internal/models"
	"forum/internal/sessions"
	"forum/internal/utils"
	"forum/internal/web"
	"log"
	"net/http"
)

//--------------------------------------------------------------------------------------|

type UserLoader interface {
	GetByID(ctx context.Context, id int) (*models.User, error)
}

//--------------------------------------------------------------------------------------|
// Identity middleware fetches the user ID and role once per request and stores it in
// the context.
//--------------------------------------------------------------------------------------|

func Identity(sm *sessions.SessionManager, userLoader UserLoader) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID := utils.GetUserID(r.Context(), r, sm)
			role := models.RoleUser

			username := ""
			if userID != 0 {
				user, err := userLoader.GetByID(r.Context(), userID)
				if err == nil && user != nil {
					role = user.Role
					username = user.Username
				} else if err != nil {
					log.Printf("[identity] failed to load user %d: %v", userID, err)
					// If it's a real error (not just user not found), return 500
					if !errors.Is(err, models.ErrUserNotFound) {
						web.HandleError(w, r, err)
						return
					}
					userID = 0
				} else {
					userID = 0
				}
			}

			identity := &models.UserIdentity{
				ID:       userID,
				Username: username,
				Role:     role,
			}

			ctx := context.WithValue(r.Context(), models.UserKey, identity)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
