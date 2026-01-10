// Package auth provides authentication and authorization functionality
// including user registration, login, logout, session management,
// and OAuth integration with Google and GitHub providers.
package auth

import (
	"context"
	"forum/internal/audit"
	"forum/internal/models"
	"forum/internal/sessions"
	"net/http"
	"time"
)

//--------------------------------------------------------------------------------------|

// UseCase defines the business logic for the auth module.
type UseCase interface {
	// Register creates a new user, logs the event, and initializes a session.
	Register(ctx context.Context, email, username, password string, age int, gender, firstName, lastName string, r *http.Request) (*models.User, string, time.Time, error)
	// Login authenticates a user, logs details, and creates a session.
	Login(ctx context.Context, email, password string, r *http.Request) (*models.User, string, time.Time, error)
	// Logout invalidates the current session and records the logout.
	Logout(ctx context.Context, sessionID string, userID int, r *http.Request) error
	// UpdateProfile modifies user details and logs the profile change.
	UpdateProfile(ctx context.Context, userID int, req *models.UpdateProfileRequest, r *http.Request) (*models.User, error)
	// GetByID retrieves a user by ID.
	GetByID(ctx context.Context, userID int) (*models.User, error)
	// HandleOAuthLogin processes OAuth-based authentication, creating or linking users as needed.
	HandleOAuthLogin(ctx context.Context, provider string, oauthID, email, name, login string) (*models.User, string, time.Time, error)
}

//--------------------------------------------------------------------------------------|

type service struct {
	repo     Repository
	sessions *sessions.SessionManager
	audit    *audit.Service
}

// NewUseCase creates a new instance of the auth usecase.
func NewUseCase(repo Repository, sessions *sessions.SessionManager, audit *audit.Service) UseCase {
	return &service{
		repo:     repo,
		sessions: sessions,
		audit:    audit,
	}
}

//--------------------------------------------------------------------------------------|

// Register creates a new user account, logs the action, and starts a session.
func (s *service) Register(ctx context.Context, email, username, password string, age int, gender, firstName, lastName string, r *http.Request) (*models.User, string, time.Time, error) {
	user, err := s.repo.Register(ctx, email, username, password, age, gender, firstName, lastName)
	if err != nil {
		return nil, "", time.Time{}, err
	}

	s.audit.Log(ctx, r, user.ID, "register", "user", user.ID, "User registered")

	session, err := s.sessions.CreateSession(ctx, user.ID)
	if err != nil {
		return nil, "", time.Time{}, err
	}

	return user, session.ID, session.ExpiresAt, nil
}

//--------------------------------------------------------------------------------------|

// Login authenticates a user, logs the action, and starts a session.
func (s *service) Login(ctx context.Context, email, password string, r *http.Request) (*models.User, string, time.Time, error) {
	user, err := s.repo.Login(ctx, email, password)
	if err != nil {
		s.audit.Log(ctx, r, 0, "login_failed", "user", 0, "Failed login attempt for "+email)
		return nil, "", time.Time{}, err
	}

	s.audit.Log(ctx, r, user.ID, "login", "user", user.ID, "User logged in")

	session, err := s.sessions.CreateSession(ctx, user.ID)
	if err != nil {
		return nil, "", time.Time{}, err
	}

	return user, session.ID, session.ExpiresAt, nil
}

//--------------------------------------------------------------------------------------|

// Logout logs the action and terminates the user's session.
func (s *service) Logout(ctx context.Context, sessionID string, userID int, r *http.Request) error {
	s.audit.Log(ctx, r, userID, "logout", "user", userID, "User logged out")
	return s.sessions.DeleteSession(ctx, sessionID)
}

//--------------------------------------------------------------------------------------|

// UpdateProfile updates a user's profile information and logs the action.
func (s *service) UpdateProfile(ctx context.Context, userID int, req *models.UpdateProfileRequest, r *http.Request) (*models.User, error) {
	user, err := s.repo.UpdateProfile(ctx, userID, req)
	if err != nil {
		return nil, err
	}

	s.audit.Log(ctx, r, userID, "update_profile", "user", user.ID, "User updated profile")
	return user, nil
}

//--------------------------------------------------------------------------------------|

// GetByID retrieves a user by their unique ID.
func (s *service) GetByID(ctx context.Context, userID int) (*models.User, error) {
	return s.repo.GetByID(ctx, userID)
}

//--------------------------------------------------------------------------------------|

// HandleOAuthLogin processes an OAuth login by finding/creating the user and starting a session.
func (s *service) HandleOAuthLogin(ctx context.Context, provider string, oauthID, email, name, login string) (*models.User, string, time.Time, error) {
	user, err := s.repo.GetByOAuthID(ctx, provider, oauthID)
	if err != nil {
		return nil, "", time.Time{}, err
	}

	if user == nil {
		if email == "" {
			return nil, "", time.Time{}, models.ErrUserNotFound
		}

		user, err = s.repo.GetByEmail(ctx, email)
		if err != nil && err != models.ErrUserNotFound {
			return nil, "", time.Time{}, err
		}

		if user == nil {
			username := name
			if username == "" {
				username = login
			}
			if username == "" {
				username = email
			}

			user, err = s.repo.CreateOAuthUser(ctx, username, email, provider, oauthID)
			if err != nil {
				return nil, "", time.Time{}, err
			}
		} else {
			if err := s.repo.LinkOAuth(ctx, user.ID, provider, oauthID); err != nil {
				return nil, "", time.Time{}, err
			}
		}
	}

	session, err := s.sessions.CreateSession(ctx, user.ID)
	if err != nil {
		return nil, "", time.Time{}, err
	}

	return user, session.ID, session.ExpiresAt, nil
}
