// Package auth provides authentication and authorization functionality
// including user registration, login, logout, session management,
// and OAuth integration with Google and GitHub providers.
package auth

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"forum/internal/audit"
	"forum/internal/models"
	"forum/internal/sessions"
	"forum/internal/testutil"
	"forum/internal/web"

	_ "github.com/mattn/go-sqlite3"
)

//--------------------------------------------------------------------------------------|

func setupTestHandler(t *testing.T, repo Repository) (*Handler, *sessions.SessionManager, func()) {
	db, cleanup := testutil.SetupTestDBWithData(t)
	sm := sessions.NewSessionManager(db, time.Hour)

	h := &Handler{
		UseCase:    NewUseCase(repo, sm, audit.NewService(nil)),
		ForceHTTPS: false,
	}

	return h, sm, cleanup
}

//--------------------------------------------------------------------------------------|

// TestHandler_Login verifies the complete login workflow, including method validation,
// successful authentication, and handling of invalid credentials.
func TestHandler_Login(t *testing.T) {
	mockRepo := &testutil.MockAuthRepo{
		LoginFunc: func(ctx context.Context, email, password string) (*models.User, error) {
			if email == testutil.ValidTestEmail && password == testutil.ValidTestPassword {
				return &models.User{ID: testutil.TestUserID, Role: models.RoleUser}, nil
			}
			return nil, models.ErrInvalidCredentials
		},
	}

	h, _, cleanup := setupTestHandler(t, mockRepo)
	defer cleanup()

	t.Run("GET Login Method Not Allowed", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/login", nil)
		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(web.OnlyMethod(http.MethodPost, h.Login))
		wrapped(w, req)

		if w.Code != http.StatusMethodNotAllowed {
			t.Errorf("GET /login status = %v, want %v", w.Code, http.StatusMethodNotAllowed)
		}
	})

	t.Run("POST Login Success", func(t *testing.T) {
		payload := map[string]string{
			"email":    testutil.ValidTestEmail,
			"password": testutil.ValidTestPassword,
		}
		jsonBody, _ := json.Marshal(payload)

		req := httptest.NewRequest("POST", "/login", strings.NewReader(string(jsonBody)))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		wrapped := web.NewAppHandler(h.Login)
		wrapped(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("POST /login status = %v, want %v", w.Code, http.StatusOK)
		}

		cookies := w.Result().Cookies()
		found := false
		for _, c := range cookies {
			if c.Name == "session_id" {
				found = true
				break
			}
		}
		if !found {
			t.Error("Session cookie not set after login")
		}
	})

	t.Run("POST Login Failure", func(t *testing.T) {
		payload := map[string]string{
			"email":    "wrong@example.com",
			"password": "wrong",
		}
		jsonBody, _ := json.Marshal(payload)

		req := httptest.NewRequest("POST", "/login", strings.NewReader(string(jsonBody)))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		wrapped := web.NewAppHandler(h.Login)
		wrapped(w, req)

		if w.Code != http.StatusUnauthorized {
			t.Errorf("POST /login failure status = %v, want %v", w.Code, http.StatusUnauthorized)
		}
	})

	t.Run("POST Login Validation Error", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/login", strings.NewReader("invalid-json"))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(h.Login)
		wrapped(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("POST /login invalid JSON status = %v, want %v", w.Code, http.StatusBadRequest)
		}
	})
}

//--------------------------------------------------------------------------------------|

// TestHandler_Register verifies the registration workflow, ensuring new users are
// correctly created, conflicts are handled, and valid sessions are established.
func TestHandler_Register(t *testing.T) {
	mockRepo := &testutil.MockAuthRepo{
		RegisterFunc: func(ctx context.Context, email, username, password string, age int, gender, firstName, lastName string) (*models.User, error) {
			if email == "taken@example.com" {
				return nil, models.ErrUserAlreadyExists
			}
			return &models.User{ID: testutil.TestUserID2, Username: username, Email: email, Age: age, Gender: gender, FirstName: firstName, LastName: lastName, Role: models.RoleUser}, nil
		},
		LoginFunc: func(ctx context.Context, email, password string) (*models.User, error) {
			return &models.User{ID: testutil.TestUserID2, Role: models.RoleUser}, nil
		},
	}

	h, _, cleanup := setupTestHandler(t, mockRepo)
	defer cleanup()

	t.Run("POST Register Success", func(t *testing.T) {
		payload := testutil.ValidRegisterRequest
		jsonBody, _ := json.Marshal(payload)

		req := httptest.NewRequest("POST", "/register", strings.NewReader(string(jsonBody)))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		wrapped := web.NewAppHandler(h.Register)
		wrapped(w, req)

		if w.Code != http.StatusCreated {
			t.Errorf("POST /register status = %v, want %v", w.Code, http.StatusCreated)
		}
	})

	t.Run("POST Register Duplicate", func(t *testing.T) {
		payload := map[string]interface{}{
			"email":    "taken@example.com",
			"username": "takenuser",
			"password": "Password123!",
			"age":      20, "gender": "male", "first_name": "Test", "last_name": "User",
		}
		jsonBody, _ := json.Marshal(payload)

		req := httptest.NewRequest("POST", "/register", strings.NewReader(string(jsonBody)))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		wrapped := web.NewAppHandler(h.Register)
		wrapped(w, req)

		if w.Code != http.StatusConflict {
			t.Errorf("POST /register duplicate status = %v, want %v", w.Code, http.StatusConflict)
		}
	})

	t.Run("POST Register Validation Error", func(t *testing.T) {
		form := url.Values{}
		form.Add("email", "invalid-email")
		form.Add("username", "u") // too short
		form.Add("password", "p") // too short

		req := httptest.NewRequest("POST", "/register", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Accept", "application/json")
		w := httptest.NewRecorder()

		wrapped := web.NewAppHandler(h.Register)
		wrapped(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("POST /register validation error status = %v, want %v", w.Code, http.StatusBadRequest)
		}
	})

	t.Run("GET Register Method Not Allowed", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/register", nil)
		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(web.OnlyMethod(http.MethodPost, h.Register))
		wrapped(w, req)

		if w.Code != http.StatusMethodNotAllowed {
			t.Errorf("GET /register status = %v, want %v", w.Code, http.StatusMethodNotAllowed)
		}
	})
}

//--------------------------------------------------------------------------------------|

// TestHandler_Logout ensures that the logout endpoint correctly invalidates
// the user session and clears the authentication cookie.
func TestHandler_Logout(t *testing.T) {
	h, sm, cleanup := setupTestHandler(t, nil)
	defer cleanup()

	t.Run("Logout Success", func(t *testing.T) {
		session, _ := sm.CreateSession(context.Background(), testutil.TestUserID)

		req := httptest.NewRequest("POST", "/logout", nil)
		req.AddCookie(&http.Cookie{Name: "session_id", Value: session.ID})
		w := httptest.NewRecorder()

		wrapped := web.NewAppHandler(h.Logout)
		wrapped(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("POST /logout status = %v, want %v", w.Code, http.StatusOK)
		}

		// Check if cookie is cleared
		cookies := w.Result().Cookies()
		found := false
		for _, c := range cookies {
			if c.Name == "session_id" && c.MaxAge == -1 {
				found = true
				break
			}
		}
		if !found {
			t.Error("Session cookie not cleared after logout")
		}
	})
}

//--------------------------------------------------------------------------------------|

// TestHandler_Me tests the endpoint for retrieving current user information,
// verifying authentication checks and JSON response structure.
func TestHandler_Me(t *testing.T) {
	t.Run("Unauthorized", func(t *testing.T) {
		h, _, cleanup := setupTestHandler(t, nil)
		defer cleanup()

		req := httptest.NewRequest("GET", "/api/me", nil)
		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(h.Me)
		wrapped(w, req)

		if w.Code != http.StatusUnauthorized {
			t.Errorf("GET /api/me unauthorized status = %v, want %v", w.Code, http.StatusUnauthorized)
		}
	})

	t.Run("Authorized Success", func(t *testing.T) {
		mockRepo := &testutil.MockAuthRepo{
			GetByIDFunc: func(ctx context.Context, id int) (*models.User, error) {
				return &models.User{ID: testutil.TestUserID, Username: testutil.ValidTestUsername}, nil
			},
		}
		h, _, cleanup := setupTestHandler(t, mockRepo)
		defer cleanup()

		req := httptest.NewRequest("GET", "/api/me", nil)
		ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: testutil.TestUserID})
		req = req.WithContext(ctx)
		w := httptest.NewRecorder()

		wrapped := web.NewAppHandler(h.Me)
		wrapped(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("GET /api/me success status = %v, want %v", w.Code, http.StatusOK)
		}

		var user models.User
		json.NewDecoder(w.Body).Decode(&user)
		if user.Username != testutil.ValidTestUsername {
			t.Errorf("Incorrect user returned: %s, want %s", user.Username, testutil.ValidTestUsername)
		}
	})

	t.Run("User Not Found", func(t *testing.T) {
		mockRepo := &testutil.MockAuthRepo{
			GetByIDFunc: func(ctx context.Context, id int) (*models.User, error) {
				return nil, sql.ErrNoRows
			},
		}
		h, _, cleanup := setupTestHandler(t, mockRepo)
		defer cleanup()

		req := httptest.NewRequest("GET", "/api/me", nil)
		ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: 1})
		req = req.WithContext(ctx)
		w := httptest.NewRecorder()

		wrapped := web.NewAppHandler(h.Me)
		wrapped(w, req)

		if w.Code != http.StatusNotFound {
			t.Errorf("GET /api/me not found status = %v, want %v", w.Code, http.StatusNotFound)
		}
	})
}

//--------------------------------------------------------------------------------------|

// TestHandler_UpdateProfile validates the user profile update endpoint,
// checking authorization limits and input validation logic.
func TestHandler_UpdateProfile(t *testing.T) {
	t.Run("Unauthorized", func(t *testing.T) {
		h, _, cleanup := setupTestHandler(t, nil)
		defer cleanup()

		req := httptest.NewRequest("PUT", "/api/profile", nil)
		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(h.UpdateProfile)
		wrapped(w, req)

		if w.Code != http.StatusUnauthorized {
			t.Errorf("PUT /api/profile unauthorized status = %v, want %v", w.Code, http.StatusUnauthorized)
		}
	})

	t.Run("Authorized Success with NULLs", func(t *testing.T) {
		mockRepo := &testutil.MockAuthRepo{
			UpdateProfileFunc: func(ctx context.Context, userID int, req *models.UpdateProfileRequest) (*models.User, error) {
				return &models.User{ID: 1, Email: req.Email}, nil
			},
		}
		h, _, cleanup := setupTestHandler(t, mockRepo)
		defer cleanup()

		payload := models.UpdateProfileRequest{
			Email: "new@example.com",
		}
		jsonBody, _ := json.Marshal(payload)

		req := httptest.NewRequest("PUT", "/api/profile", strings.NewReader(string(jsonBody)))
		req.Header.Set("Content-Type", "application/json")
		// Simulate a user identity
		ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: 1})
		req = req.WithContext(ctx)
		w := httptest.NewRecorder()

		wrapped := web.NewAppHandler(h.UpdateProfile)
		wrapped(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("PUT /api/profile success status = %v, want %v", w.Code, http.StatusOK)
		}
	})

	t.Run("Invalid Email", func(t *testing.T) {
		h, _, cleanup := setupTestHandler(t, nil)
		defer cleanup()

		payload := models.UpdateProfileRequest{
			Email: "invalid-email",
		}
		jsonBody, _ := json.Marshal(payload)

		req := httptest.NewRequest("PUT", "/api/profile", strings.NewReader(string(jsonBody)))
		req.Header.Set("Content-Type", "application/json")
		ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: 1})
		req = req.WithContext(ctx)
		w := httptest.NewRecorder()

		wrapped := web.NewAppHandler(h.UpdateProfile)
		wrapped(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("PUT /api/profile invalid email status = %v, want %v", w.Code, http.StatusBadRequest)
		}
	})

	t.Run("Invalid Password", func(t *testing.T) {
		h, _, cleanup := setupTestHandler(t, nil)
		defer cleanup()

		payload := models.UpdateProfileRequest{
			Email:    "valid@example.com",
			Password: "short",
		}
		jsonBody, _ := json.Marshal(payload)

		req := httptest.NewRequest("PUT", "/api/profile", strings.NewReader(string(jsonBody)))
		req.Header.Set("Content-Type", "application/json")
		ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: 1})
		req = req.WithContext(ctx)
		w := httptest.NewRecorder()

		wrapped := web.NewAppHandler(h.UpdateProfile)
		wrapped(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("PUT /api/profile invalid password status = %v, want %v", w.Code, http.StatusBadRequest)
		}
	})

	t.Run("Method Not Allowed", func(t *testing.T) {
		h, _, cleanup := setupTestHandler(t, nil)
		defer cleanup()

		req := httptest.NewRequest("POST", "/api/profile", nil)
		ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: 1})
		req = req.WithContext(ctx)
		w := httptest.NewRecorder()

		wrapped := web.NewAppHandler(web.OnlyMethod(http.MethodPut, h.UpdateProfile))
		wrapped(w, req)

		if w.Code != http.StatusMethodNotAllowed {
			t.Errorf("POST /api/profile status = %v, want %v", w.Code, http.StatusMethodNotAllowed)
		}
	})
}
