package auth

import (
	"context"
	"database/sql"
	"errors"
	"forum/internal/audit"
	"forum/internal/models"
	"forum/internal/sessions"
	"forum/internal/testutil"
	"net/http/httptest"
	"testing"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

//--------------------------------------------------------------------------------------|

func TestUseCase_Register(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		mockRepo := &testutil.MockAuthRepo{
			RegisterFunc: func(ctx context.Context, email, username, password string, age int, gender, firstName, lastName string) (*models.User, error) {
				return &models.User{ID: 1, Email: email, Username: username}, nil
			},
		}
		db, _ := sql.Open("sqlite3", ":memory:")
		defer db.Close()
		db.Exec(`CREATE TABLE sessions (id TEXT PRIMARY KEY, user_id INTEGER, created_at DATETIME, expires_at DATETIME)`)
		mockSessions := sessions.NewSessionManager(db, time.Hour)
		mockAudit := audit.NewService(&testutil.MockAuditRepo{})

		uc := NewUseCase(mockRepo, mockSessions, mockAudit)

		user, sessionID, expiresAt, err := uc.Register(context.Background(), "test@example.com", "testuser", "password123", 25, "male", "Test", "User", httptest.NewRequest("POST", "/", nil))
		if err != nil {
			t.Errorf("Register failed: %v", err)
		}
		if user == nil {
			t.Error("Expected user, got nil")
		}
		if sessionID == "" {
			t.Error("Expected session ID, got empty string")
		}
		if expiresAt.IsZero() {
			t.Error("Expected expiration time, got zero")
		}
	})

	t.Run("Repository Error", func(t *testing.T) {
		mockRepo := &testutil.MockAuthRepo{
			RegisterFunc: func(ctx context.Context, email, username, password string, age int, gender, firstName, lastName string) (*models.User, error) {
				return nil, errors.New("email already exists")
			},
		}

		uc := NewUseCase(mockRepo, nil, nil)

		_, _, _, err := uc.Register(context.Background(), "test@example.com", "testuser", "password123", 25, "male", "Test", "User", nil)
		if err == nil {
			t.Error("Expected error, got nil")
		}
	})
}

//--------------------------------------------------------------------------------------|

func TestUseCase_Login(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		mockRepo := &testutil.MockAuthRepo{
			LoginFunc: func(ctx context.Context, email, password string) (*models.User, error) {
				return &models.User{ID: 1, Email: email}, nil
			},
		}
		db, _ := sql.Open("sqlite3", ":memory:")
		defer db.Close()
		db.Exec(`CREATE TABLE sessions (id TEXT PRIMARY KEY, user_id INTEGER, created_at DATETIME, expires_at DATETIME)`)
		mockSessions := sessions.NewSessionManager(db, time.Hour)
		mockAudit := audit.NewService(&testutil.MockAuditRepo{})

		uc := NewUseCase(mockRepo, mockSessions, mockAudit)

		user, sessionID, expiresAt, err := uc.Login(context.Background(), "test@example.com", "password123", httptest.NewRequest("POST", "/", nil))
		if err != nil {
			t.Errorf("Login failed: %v", err)
		}
		if user == nil {
			t.Error("Expected user, got nil")
		}
		if sessionID == "" {
			t.Error("Expected session ID, got empty string")
		}
		if expiresAt.IsZero() {
			t.Error("Expected expiration time, got zero")
		}
	})

	t.Run("Invalid Credentials", func(t *testing.T) {
		mockRepo := &testutil.MockAuthRepo{
			LoginFunc: func(ctx context.Context, email, password string) (*models.User, error) {
				return nil, errors.New("invalid credentials")
			},
		}
		mockAudit := audit.NewService(&testutil.MockAuditRepo{})

		uc := NewUseCase(mockRepo, nil, mockAudit)

		_, _, _, err := uc.Login(context.Background(), "test@example.com", "wrongpassword", httptest.NewRequest("POST", "/", nil))
		if err == nil {
			t.Error("Expected error, got nil")
		}
	})
}

//--------------------------------------------------------------------------------------|

func TestUseCase_Logout(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		db, _ := sql.Open("sqlite3", ":memory:")
		defer db.Close()
		db.Exec(`CREATE TABLE sessions (id TEXT PRIMARY KEY, user_id INTEGER, created_at DATETIME, expires_at DATETIME)`)
		mockSessions := sessions.NewSessionManager(db, time.Hour)
		mockAudit := audit.NewService(&testutil.MockAuditRepo{})

		// Create a session first
		session, _ := mockSessions.CreateSession(context.Background(), 1)

		uc := NewUseCase(nil, mockSessions, mockAudit)

		err := uc.Logout(context.Background(), session.ID, 1, httptest.NewRequest("POST", "/", nil))
		if err != nil {
			t.Errorf("Logout failed: %v", err)
		}
	})
}

//--------------------------------------------------------------------------------------|

func TestUseCase_UpdateProfile(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		mockRepo := &testutil.MockAuthRepo{
			UpdateProfileFunc: func(ctx context.Context, userID int, req *models.UpdateProfileRequest) (*models.User, error) {
				return &models.User{ID: userID, Email: req.Email}, nil
			},
		}
		mockAudit := audit.NewService(&testutil.MockAuditRepo{})

		uc := NewUseCase(mockRepo, nil, mockAudit)

		req := &models.UpdateProfileRequest{Email: "newemail@example.com"}
		user, err := uc.UpdateProfile(context.Background(), 1, req, httptest.NewRequest("PUT", "/", nil))
		if err != nil {
			t.Errorf("UpdateProfile failed: %v", err)
		}
		if user == nil {
			t.Error("Expected user, got nil")
		}
	})

	t.Run("Repository Error", func(t *testing.T) {
		mockRepo := &testutil.MockAuthRepo{
			UpdateProfileFunc: func(ctx context.Context, userID int, req *models.UpdateProfileRequest) (*models.User, error) {
				return nil, errors.New("email already taken")
			},
		}

		uc := NewUseCase(mockRepo, nil, nil)

		req := &models.UpdateProfileRequest{Email: "taken@example.com"}
		_, err := uc.UpdateProfile(context.Background(), 1, req, nil)
		if err == nil {
			t.Error("Expected error, got nil")
		}
	})
}

//--------------------------------------------------------------------------------------|

func TestUseCase_HandleOAuthLogin(t *testing.T) {
	t.Run("Existing User by OAuth ID", func(t *testing.T) {
		mockRepo := &testutil.MockAuthRepo{
			GetByOAuthIDFunc: func(ctx context.Context, provider, oauthID string) (*models.User, error) {
				return &models.User{ID: 1, Email: "test@example.com"}, nil
			},
		}
		db, _ := sql.Open("sqlite3", ":memory:")
		defer db.Close()
		db.Exec(`CREATE TABLE sessions (id TEXT PRIMARY KEY, user_id INTEGER, created_at DATETIME, expires_at DATETIME)`)
		mockSessions := sessions.NewSessionManager(db, time.Hour)

		uc := NewUseCase(mockRepo, mockSessions, nil)

		user, sessionID, expiresAt, err := uc.HandleOAuthLogin(context.Background(), "google", "oauth123", "test@example.com", "Test User", "testuser")
		if err != nil {
			t.Errorf("HandleOAuthLogin failed: %v", err)
		}
		if user == nil {
			t.Error("Expected user, got nil")
		}
		if sessionID == "" {
			t.Error("Expected session ID, got empty string")
		}
		if expiresAt.IsZero() {
			t.Error("Expected expiration time, got zero")
		}
	})

	t.Run("New User Creation", func(t *testing.T) {
		mockRepo := &testutil.MockAuthRepo{
			GetByOAuthIDFunc: func(ctx context.Context, provider, oauthID string) (*models.User, error) {
				return nil, nil
			},
			GetByEmailFunc: func(ctx context.Context, email string) (*models.User, error) {
				return nil, nil
			},
			CreateOAuthUserFunc: func(ctx context.Context, username, email, provider, oauthID string) (*models.User, error) {
				return &models.User{ID: 2, Email: email, Username: username}, nil
			},
		}
		db, _ := sql.Open("sqlite3", ":memory:")
		defer db.Close()
		db.Exec(`CREATE TABLE sessions (id TEXT PRIMARY KEY, user_id INTEGER, created_at DATETIME, expires_at DATETIME)`)
		mockSessions := sessions.NewSessionManager(db, time.Hour)

		uc := NewUseCase(mockRepo, mockSessions, nil)

		user, sessionID, _, err := uc.HandleOAuthLogin(context.Background(), "github", "oauth456", "new@example.com", "New User", "newuser")
		if err != nil {
			t.Errorf("HandleOAuthLogin failed: %v", err)
		}
		if user == nil || user.ID != 2 {
			t.Error("Expected new user to be created")
		}
		if sessionID == "" {
			t.Error("Expected session ID, got empty string")
		}
	})

	t.Run("Link OAuth to Existing Email", func(t *testing.T) {
		mockRepo := &testutil.MockAuthRepo{
			GetByOAuthIDFunc: func(ctx context.Context, provider, oauthID string) (*models.User, error) {
				return nil, nil
			},
			GetByEmailFunc: func(ctx context.Context, email string) (*models.User, error) {
				return &models.User{ID: 3, Email: email}, nil
			},
			LinkOAuthFunc: func(ctx context.Context, userID int, provider, oauthID string) error {
				return nil
			},
		}
		db, _ := sql.Open("sqlite3", ":memory:")
		defer db.Close()
		db.Exec(`CREATE TABLE sessions (id TEXT PRIMARY KEY, user_id INTEGER, created_at DATETIME, expires_at DATETIME)`)
		mockSessions := sessions.NewSessionManager(db, time.Hour)

		uc := NewUseCase(mockRepo, mockSessions, nil)

		user, _, _, err := uc.HandleOAuthLogin(context.Background(), "google", "oauth789", "existing@example.com", "", "")
		if err != nil {
			t.Errorf("HandleOAuthLogin failed: %v", err)
		}
		if user == nil || user.ID != 3 {
			t.Error("Expected existing user to be linked")
		}
	})

	t.Run("Missing Email", func(t *testing.T) {
		mockRepo := &testutil.MockAuthRepo{
			GetByOAuthIDFunc: func(ctx context.Context, provider, oauthID string) (*models.User, error) {
				return nil, nil
			},
		}

		uc := NewUseCase(mockRepo, nil, nil)

		_, _, _, err := uc.HandleOAuthLogin(context.Background(), "google", "oauth999", "", "User", "user")
		if err == nil {
			t.Error("Expected error for missing email, got nil")
		}
	})
}
