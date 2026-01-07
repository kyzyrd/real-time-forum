package auth

import (
	"context"
	"database/sql"
	"encoding/json"
	"forum/internal/validator"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"forum/internal/models"
	"forum/internal/sessions"
	"forum/internal/web"

	_ "github.com/mattn/go-sqlite3"
)

//--------------------------------------------------------------------------------------|

// MockRepository implements Repository interface
type MockRepository struct {
	Repository
	RegisterFunc        func(ctx context.Context, email, username, password string, age int, gender, firstName, lastName string) (*models.User, error)
	LoginFunc           func(ctx context.Context, email, password string) (*models.User, error)
	GetByOAuthIDFunc    func(ctx context.Context, provider, oauthID string) (*models.User, error)
	GetByEmailFunc      func(ctx context.Context, email string) (*models.User, error)
	GetByIDFunc         func(ctx context.Context, id int) (*models.User, error)
	LinkOAuthFunc       func(ctx context.Context, userID int, provider, oauthID string) error
	CreateOAuthUserFunc func(ctx context.Context, username, email, provider, oauthID string) (*models.User, error)
	UpdateProfileFunc   func(ctx context.Context, userID int, req *models.UpdateProfileRequest) (*models.User, error)
}

func (m *MockRepository) Register(ctx context.Context, email, username, password string, age int, gender, firstName, lastName string) (*models.User, error) {
	if m.RegisterFunc != nil {
		return m.RegisterFunc(ctx, email, username, password, age, gender, firstName, lastName)
	}
	return &models.User{ID: 1, Email: email, Username: username}, nil
}
func (m *MockRepository) Login(ctx context.Context, email, password string) (*models.User, error) {
	if m.LoginFunc != nil {
		return m.LoginFunc(ctx, email, password)
	}
	return &models.User{ID: 1, Role: models.RoleUser}, nil
}
func (m *MockRepository) GetByOAuthID(ctx context.Context, provider, oauthID string) (*models.User, error) {
	if m.GetByOAuthIDFunc != nil {
		return m.GetByOAuthIDFunc(ctx, provider, oauthID)
	}
	return nil, nil
}
func (m *MockRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	if m.GetByEmailFunc != nil {
		return m.GetByEmailFunc(ctx, email)
	}
	return nil, nil
}
func (m *MockRepository) GetByID(ctx context.Context, id int) (*models.User, error) {
	if m.GetByIDFunc != nil {
		return m.GetByIDFunc(ctx, id)
	}
	return &models.User{ID: id}, nil
}
func (m *MockRepository) LinkOAuth(ctx context.Context, userID int, provider, oauthID string) error {
	if m.LinkOAuthFunc != nil {
		return m.LinkOAuthFunc(ctx, userID, provider, oauthID)
	}
	return nil
}
func (m *MockRepository) CreateOAuthUser(ctx context.Context, username, email, provider, oauthID string) (*models.User, error) {
	if m.CreateOAuthUserFunc != nil {
		return m.CreateOAuthUserFunc(ctx, username, email, provider, oauthID)
	}
	return &models.User{ID: 1, Username: username, Email: email}, nil
}
func (m *MockRepository) UpdateProfile(ctx context.Context, userID int, req *models.UpdateProfileRequest) (*models.User, error) {
	if m.UpdateProfileFunc != nil {
		return m.UpdateProfileFunc(ctx, userID, req)
	}
	return &models.User{ID: userID, Email: req.Email}, nil
}

//--------------------------------------------------------------------------------------|

func setupTestHandler(t *testing.T, repo Repository) (*Handler, *sessions.SessionManager, func()) {
	db, err := sql.Open("sqlite3", ":memory:?_foreign_keys=on")
	if err != nil {
		t.Fatalf("Failed to open db: %v", err)
	}
	db.Exec(`CREATE TABLE users (id INTEGER PRIMARY KEY, email TEXT, username TEXT, password_hash TEXT, age INTEGER, gender TEXT, first_name TEXT, last_name TEXT, role TEXT)`)
	db.Exec(`CREATE TABLE sessions (id TEXT PRIMARY KEY, user_id INTEGER, created_at DATETIME, expires_at DATETIME)`)
	sm := sessions.NewSessionManager(db, time.Hour)

	// Create a temporary directory for templates

	h := &Handler{
		Repo:       repo,
		Sessions:   sm,
		ForceHTTPS: false,
	}

	cleanup := func() {
		db.Close()
	}

	return h, sm, cleanup
}

//--------------------------------------------------------------------------------------|

func TestHandler_Login(t *testing.T) {
	mockRepo := &MockRepository{
		LoginFunc: func(ctx context.Context, email, password string) (*models.User, error) {
			if email == "test@example.com" && password == "Password123!" {
				return &models.User{ID: 1, Role: models.RoleUser}, nil
			}
			return nil, validator.ErrInvalidCredentials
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
			"email":    "test@example.com",
			"password": "Password123!",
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

		// My handler uses JSON decode for payload. If payload structure is valid, it calls Repo.Login.
		// Repo login usually checks creds. If I want validation error (bad request), I might need bad JSON.
		// Or if handler strictly validates inputs.
		// Handler doesn't seem to validate fields explicitly BEFORE repo call, except validation inside Repo?
		// Repo Login checks creds.
		// Let's send invalid JSON for BadRequest test.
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

func TestHandler_Register(t *testing.T) {
	mockRepo := &MockRepository{
		RegisterFunc: func(ctx context.Context, email, username, password string, age int, gender, firstName, lastName string) (*models.User, error) {
			if email == "taken@example.com" {
				return nil, validator.ErrUserAlreadyExists
			}
			return &models.User{ID: 2, Username: username, Email: email, Age: age, Gender: gender, FirstName: firstName, LastName: lastName, Role: models.RoleUser}, nil
		},
		LoginFunc: func(ctx context.Context, email, password string) (*models.User, error) {
			return &models.User{ID: 2, Role: models.RoleUser}, nil
		},
	}

	h, _, cleanup := setupTestHandler(t, mockRepo)
	defer cleanup()

	t.Run("POST Register Success", func(t *testing.T) {
		payload := map[string]interface{}{
			"email":      "new@example.com",
			"username":   "newuser",
			"password":   "Password123!",
			"age":        20,
			"gender":     "male",
			"first_name": "Test",
			"last_name":  "User",
		}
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

func TestHandler_Logout(t *testing.T) {
	h, sm, cleanup := setupTestHandler(t, nil)
	defer cleanup()

	t.Run("Logout Success", func(t *testing.T) {
		session, _ := sm.CreateSession(context.Background(), 1)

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
		mockRepo := &MockRepository{
			GetByIDFunc: func(ctx context.Context, id int) (*models.User, error) {
				return &models.User{ID: 1, Username: "testuser"}, nil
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

		if w.Code != http.StatusOK {
			t.Errorf("GET /api/me success status = %v, want %v", w.Code, http.StatusOK)
		}

		var user models.User
		json.NewDecoder(w.Body).Decode(&user)
		if user.Username != "testuser" {
			t.Errorf("Incorrect user returned: %s", user.Username)
		}
	})

	t.Run("User Not Found", func(t *testing.T) {
		mockRepo := &MockRepository{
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
		mockRepo := &MockRepository{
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
