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
	"strconv"
)

//--------------------------------------------------------------------------------------|

type Handler struct {
	Repo       Repository
	Templates  *web.TemplateStore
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
		return h.Templates.RenderTemplate(w, web.TemplateRegister, web.LayoutData{
			Data: map[string]any{},
		})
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
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(code)
				json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
				return nil
			}

			session, err := h.Sessions.CreateSession(r.Context(), user.ID)
			if err != nil {
				return err
			}
			SetAuthCookie(w, session.ID, session.ExpiresAt, h.ForceHTTPS)
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(user)
			return nil
		}

		if err := r.ParseForm(); err != nil {
			return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid form data")}
		}

		email := r.FormValue("email")
		username := r.FormValue("username")
		password := r.FormValue("password")
		age, _ := strconv.Atoi(r.FormValue("age"))
		gender := r.FormValue("gender")
		firstName := r.FormValue("firstName")
		lastName := r.FormValue("lastName")

		// Simplified validation for MPA fallback
		if err := validator.ValidateEmail(email); err != nil {
			h.renderRegisterForm(w, email, username, err.Error())
			return nil
		}

		user, err := h.Repo.Register(r.Context(), email, username, password, age, gender, firstName, lastName)
		if err != nil {
			errMsg := "Registration failed"
			if errors.Is(err, validator.ErrUserAlreadyExists) {
				errMsg = "Email or username is already taken"
			}
			h.renderRegisterForm(w, email, username, errMsg)
			return nil
		}

		return h.handleSuccessfulLogin(w, r, user.ID, user.Role)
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
		return h.Templates.RenderTemplate(w, web.TemplateLogin, web.LayoutData{
			Data: map[string]any{},
		})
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
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				json.NewEncoder(w).Encode(map[string]string{"error": "Invalid credentials"})
				return nil
			}

			session, err := h.Sessions.CreateSession(r.Context(), user.ID)
			if err != nil {
				return err
			}
			SetAuthCookie(w, session.ID, session.ExpiresAt, h.ForceHTTPS)
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(user)
			return nil
		}

		if err := r.ParseForm(); err != nil {
			return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid form data")}
		}

		email := r.FormValue("email")
		password := r.FormValue("password")

		user, err := h.Repo.Login(r.Context(), email, password)
		if err != nil {
			h.renderLoginForm(w, email, "Invalid credentials")
			return nil
		}

		return h.handleSuccessfulLogin(w, r, user.ID, user.Role)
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
	http.Redirect(w, r, web.RoutePosts, http.StatusSeeOther)
	return nil
}

//--------------------------------------------------------------------------------------|

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) error {
	identity := models.GetIdentity(r.Context())
	if identity.ID == 0 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Unauthorized"})
		return nil
	}

	// Fetch full user info if needed, or just return identity
	user, err := h.Repo.GetByID(r.Context(), identity.ID)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "User not found"})
		return nil
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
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

func (h *Handler) handleSuccessfulLogin(w http.ResponseWriter, r *http.Request, userID int, role string) error {
	session, err := h.Sessions.CreateSession(r.Context(), userID)
	if err != nil {
		return err
	}

	SetAuthCookie(w, session.ID, session.ExpiresAt, h.ForceHTTPS)
	http.Redirect(w, r, web.RoutePosts, http.StatusSeeOther)
	return nil
}

//--------------------------------------------------------------------------------------|

func (h *Handler) renderLoginForm(w http.ResponseWriter, email, errorMsg string) {
	_ = h.Templates.RenderTemplate(w, web.TemplateLogin, web.LayoutData{
		Data: map[string]any{
			"Error": errorMsg,
			"Email": email,
		},
	})
}

//--------------------------------------------------------------------------------------|

func (h *Handler) renderRegisterForm(w http.ResponseWriter, email, username, errorMsg string) {
	_ = h.Templates.RenderTemplate(w, web.TemplateRegister, web.LayoutData{
		Data: map[string]any{
			"Error":    errorMsg,
			"Email":    email,
			"Username": username,
		},
	})
}
