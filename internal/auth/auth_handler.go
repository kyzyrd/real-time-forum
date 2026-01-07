// Package auth provides authentication and authorization functionality
// including user registration, login, logout, session management,
// and OAuth integration with Google and GitHub providers.
package auth

import (
	"errors"
	"log"
	"net/http"
	"time"

	"forum/internal/audit"
	"forum/internal/models"
	"forum/internal/sessions"
	"forum/internal/web"
)

//--------------------------------------------------------------------------------------|

type Handler struct {
	Repo       Repository
	Sessions   *sessions.SessionManager
	ForceHTTPS bool
	OAuthCfg   OAuthConfig
	Audit      *audit.Service
}

//--------------------------------------------------------------------------------------|
// Register handles user registration.
// Separate handlers for GET and POST are wrapped in decorators.
//--------------------------------------------------------------------------------------|

func (h *Handler) Register(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {
	var req models.RegisterRequest
	if err := web.ParseJSON(r, &req); err != nil {
		return err
	}

	if err := req.Validate(); err != nil {
		return web.StatusError{Code: http.StatusBadRequest, Err: err}
	}

	user, err := h.Repo.Register(r.Context(), req.Email, req.Username, req.Password, req.Age, req.Gender, req.FirstName, req.LastName)
	if err != nil {
		return err
	}

	h.Audit.Log(r.Context(), r, user.ID, "register", "user", user.ID, "User registered")

	session, err := h.Sessions.CreateSession(r.Context(), user.ID)
	if err != nil {
		return err
	}
	SetAuthCookie(w, session.ID, session.ExpiresAt, h.ForceHTTPS)
	web.JSONResponse(w, http.StatusCreated, user)
	return nil
}

//--------------------------------------------------------------------------------------|
// Login handles user login.
//--------------------------------------------------------------------------------------|

func (h *Handler) Login(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {
	var req models.LoginRequest
	if err := web.ParseJSON(r, &req); err != nil {
		return err
	}

	user, err := h.Repo.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		h.Audit.Log(r.Context(), r, 0, "login_failed", "user", 0, "Failed login attempt for "+req.Email)
		return err
	}

	h.Audit.Log(r.Context(), r, user.ID, "login", "user", user.ID, "User logged in")

	session, err := h.Sessions.CreateSession(r.Context(), user.ID)
	if err != nil {
		return err
	}
	SetAuthCookie(w, session.ID, session.ExpiresAt, h.ForceHTTPS)
	web.JSONResponse(w, http.StatusOK, user)
	return nil
}

//--------------------------------------------------------------------------------------|
// Logout handles user logout.
//--------------------------------------------------------------------------------------|

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {
	cookie, err := r.Cookie(web.CookieSessionID)
	if err == nil {
		h.Audit.Log(r.Context(), r, identity.ID, "logout", "user", identity.ID, "User logged out")
		if err := h.Sessions.DeleteSession(r.Context(), cookie.Value); err != nil {
			log.Printf("Failed to delete session: %v", err)
		}
	}

	clearAuthCookie(w)
	web.JSONResponse(w, http.StatusOK, map[string]string{"status": "ok"})
	return nil
}

//--------------------------------------------------------------------------------------|

func (h *Handler) Me(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {
	if identity.ID == 0 {
		return web.StatusError{Code: http.StatusUnauthorized, Err: errors.New("unauthorized")}
	}
	user, err := h.Repo.GetByID(r.Context(), identity.ID)
	if err != nil {
		return err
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

func (h *Handler) UpdateProfile(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {

	if identity.ID == 0 {
		return web.StatusError{Code: http.StatusUnauthorized, Err: errors.New("unauthorized")}
	}

	var req models.UpdateProfileRequest
	if err := web.ParseJSON(r, &req); err != nil {
		return err
	}

	if err := req.Validate(); err != nil {
		return web.StatusError{Code: http.StatusBadRequest, Err: err}
	}

	user, err := h.Repo.UpdateProfile(r.Context(), identity.ID, &req)
	if err != nil {
		return err
	}

	h.Audit.Log(r.Context(), r, identity.ID, "update_profile", "user", user.ID, "User updated profile")

	web.JSONResponse(w, http.StatusOK, user)
	return nil
}
