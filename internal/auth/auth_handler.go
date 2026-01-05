// Package auth provides authentication and authorization functionality
// including user registration, login, logout, session management,
// and OAuth integration with Google and GitHub providers.
package auth

import (
	"errors"
	"log"
	"net/http"
	"time"

	"encoding/json"
	"forum/internal/models"
	"forum/internal/sessions"
	"forum/internal/validator"
	"forum/internal/web"
)

//--------------------------------------------------------------------------------------|

type Handler struct {
	Repo       Repository
	Sessions   *sessions.SessionManager
	ForceHTTPS bool
	OAuthCfg   OAuthConfig
}

//--------------------------------------------------------------------------------------|
// Register handles user registration.
// Separate handlers for GET and POST are wrapped in decorators.
//--------------------------------------------------------------------------------------|

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) error {
	return h.handleRegister(w, r)
}

//--------------------------------------------------------------------------------------|
// handleRegister handles the registration process.
//--------------------------------------------------------------------------------------|

func (h *Handler) handleRegister(w http.ResponseWriter, r *http.Request) error {
	switch r.Method {
	case http.MethodGet:
		return web.StatusError{Code: http.StatusMethodNotAllowed, Err: errors.New("Method not allowed")}
	case http.MethodPost:
		if r.Header.Get("Content-Type") == "application/json" {
			var req struct {
				Email     string `json:"email"`
				Username  string `json:"username"`
				Password  string `json:"password"`
				Age       int    `json:"age"`
				Gender    string `json:"gender"`
				FirstName string `json:"first_name"`
				LastName  string `json:"last_name"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid JSON")}
			}

			user, err := h.Repo.Register(r.Context(), req.Email, req.Username, req.Password, req.Age, req.Gender, req.FirstName, req.LastName)
			if err != nil {
				code := http.StatusInternalServerError
				if errors.Is(err, validator.ErrUserAlreadyExists) {
					code = http.StatusConflict
				}
				web.JSONResponse(w, code, map[string]string{"error": err.Error()})
				return nil
			}

			session, err := h.Sessions.CreateSession(r.Context(), user.ID)
			if err != nil {
				return err
			}
			SetAuthCookie(w, session.ID, session.ExpiresAt, h.ForceHTTPS)
			web.JSONResponse(w, http.StatusCreated, user)
			return nil
		}
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Content-Type must be application/json")}
	default:
		return web.StatusError{Code: http.StatusMethodNotAllowed, Err: errors.New("Method not allowed")}
	}
}

//--------------------------------------------------------------------------------------|
// Login handles user login.
//--------------------------------------------------------------------------------------|

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) error {
	return h.handleLogin(w, r)
}

func (h *Handler) handleLogin(w http.ResponseWriter, r *http.Request) error {
	switch r.Method {
	case http.MethodGet:
		return web.StatusError{Code: http.StatusMethodNotAllowed, Err: errors.New("Method not allowed")}
	case http.MethodPost:
		if r.Header.Get("Content-Type") == "application/json" {
			var req struct {
				Email    string `json:"email"`
				Password string `json:"password"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid JSON")}
			}

			user, err := h.Repo.Login(r.Context(), req.Email, req.Password)
			if err != nil {
				web.JSONResponse(w, http.StatusUnauthorized, map[string]string{"error": "Invalid credentials"})
				return nil
			}

			session, err := h.Sessions.CreateSession(r.Context(), user.ID)
			if err != nil {
				return err
			}
			SetAuthCookie(w, session.ID, session.ExpiresAt, h.ForceHTTPS)
			web.JSONResponse(w, http.StatusOK, user)
			return nil
		}
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Content-Type must be application/json")}
	default:
		return web.StatusError{Code: http.StatusMethodNotAllowed, Err: errors.New("Method not allowed")}
	}
}

//--------------------------------------------------------------------------------------|
// Logout handles user logout.
//--------------------------------------------------------------------------------------|

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) error {
	cookie, err := r.Cookie(web.CookieSessionID)
	if err == nil {
		if err := h.Sessions.DeleteSession(r.Context(), cookie.Value); err != nil {
			log.Printf("Failed to delete session: %v", err)
		}
	}

	clearAuthCookie(w)
	web.JSONResponse(w, http.StatusOK, map[string]string{"status": "ok"})
	return nil
}

//--------------------------------------------------------------------------------------|

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) error {
	identity := models.GetIdentity(r.Context())
	if identity.ID == 0 {
		web.JSONResponse(w, http.StatusUnauthorized, map[string]string{"error": "Unauthorized"})
		return nil
	}

	// Fetch full user info if needed, or just return identity
	user, err := h.Repo.GetByID(r.Context(), identity.ID)
	if err != nil {
		web.JSONResponse(w, http.StatusNotFound, map[string]string{"error": "User not found"})
		return nil
	}

	web.JSONResponse(w, http.StatusOK, user)
	return nil
}

//--------------------------------------------------------------------------------------|

func SetAuthCookie(w http.ResponseWriter, sessionID string, expiresAt time.Time, forceHTTPS bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     web.CookieSessionID,
		Value:    sessionID,
		Path:     "/",
		HttpOnly: true,
		Secure:   forceHTTPS,
		SameSite: http.SameSiteLaxMode,
		Expires:  expiresAt,
	})
}

//--------------------------------------------------------------------------------------|

func clearAuthCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     web.CookieSessionID,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HttpOnly: true,
	})
}

//--------------------------------------------------------------------------------------|

func (h *Handler) UpdateProfile(w http.ResponseWriter, r *http.Request) error {
	if r.Method != http.MethodPut {
		return web.StatusError{Code: http.StatusMethodNotAllowed, Err: errors.New("Method not allowed")}
	}

	identity := models.GetIdentity(r.Context())
	if identity.ID == 0 {
		return web.StatusError{Code: http.StatusUnauthorized, Err: errors.New("Unauthorized")}
	}

	var req models.UpdateProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid JSON")}
	}

	// Basic validation could be added here or in the repo
	user, err := h.Repo.UpdateProfile(r.Context(), identity.ID, &req)
	if err != nil {
		code := http.StatusInternalServerError
		if errors.Is(err, validator.ErrUserAlreadyExists) {
			code = http.StatusConflict
		}
		web.JSONResponse(w, code, map[string]string{"error": err.Error()})
		return nil
	}

	web.JSONResponse(w, http.StatusOK, user)
	return nil
}
