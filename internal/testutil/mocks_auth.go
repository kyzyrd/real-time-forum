package testutil

import (
	"context"
	"forum/internal/models"
)

//--------------------------------------------------------------------------------------|

// MockAuthRepo provides a mock implementation of the auth repository.
type MockAuthRepo struct {
	RegisterFunc        func(ctx context.Context, email, username, password string, age int, gender, firstName, lastName string) (*models.User, error)
	LoginFunc           func(ctx context.Context, email, password string) (*models.User, error)
	GetByOAuthIDFunc    func(ctx context.Context, provider, oauthID string) (*models.User, error)
	GetByEmailFunc      func(ctx context.Context, email string) (*models.User, error)
	GetByIDFunc         func(ctx context.Context, id int) (*models.User, error)
	LinkOAuthFunc       func(ctx context.Context, userID int, provider, oauthID string) error
	CreateOAuthUserFunc func(ctx context.Context, username, email, provider, oauthID string) (*models.User, error)
	UpdateProfileFunc   func(ctx context.Context, userID int, req *models.UpdateProfileRequest) (*models.User, error)
}

// Register calls the mock RegisterFunc or returns a default success response.
func (m *MockAuthRepo) Register(ctx context.Context, email, username, password string, age int, gender, firstName, lastName string) (*models.User, error) {
	if m.RegisterFunc != nil {
		return m.RegisterFunc(ctx, email, username, password, age, gender, firstName, lastName)
	}
	return &models.User{ID: 1, Email: email, Username: username}, nil
}

// Login calls the mock LoginFunc or returns a default success response.
func (m *MockAuthRepo) Login(ctx context.Context, email, password string) (*models.User, error) {
	if m.LoginFunc != nil {
		return m.LoginFunc(ctx, email, password)
	}
	return &models.User{ID: 1, Role: models.RoleUser}, nil
}

// GetByOAuthID calls the mock GetByOAuthIDFunc or returns nil.
func (m *MockAuthRepo) GetByOAuthID(ctx context.Context, provider, oauthID string) (*models.User, error) {
	if m.GetByOAuthIDFunc != nil {
		return m.GetByOAuthIDFunc(ctx, provider, oauthID)
	}
	return nil, nil
}

// GetByEmail calls the mock GetByEmailFunc or returns nil.
func (m *MockAuthRepo) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	if m.GetByEmailFunc != nil {
		return m.GetByEmailFunc(ctx, email)
	}
	return nil, nil
}

// GetByID calls the mock GetByIDFunc or returns a basic user model.
func (m *MockAuthRepo) GetByID(ctx context.Context, id int) (*models.User, error) {
	if m.GetByIDFunc != nil {
		return m.GetByIDFunc(ctx, id)
	}
	return &models.User{ID: id}, nil
}

// LinkOAuth calls the mock LinkOAuthFunc or returns nil.
func (m *MockAuthRepo) LinkOAuth(ctx context.Context, userID int, provider, oauthID string) error {
	if m.LinkOAuthFunc != nil {
		return m.LinkOAuthFunc(ctx, userID, provider, oauthID)
	}
	return nil
}

// CreateOAuthUser calls the mock CreateOAuthUserFunc or returns a new user model.
func (m *MockAuthRepo) CreateOAuthUser(ctx context.Context, username, email, provider, oauthID string) (*models.User, error) {
	if m.CreateOAuthUserFunc != nil {
		return m.CreateOAuthUserFunc(ctx, username, email, provider, oauthID)
	}
	return &models.User{ID: 1, Username: username, Email: email}, nil
}

// UpdateProfile calls the mock UpdateProfileFunc or returns a success status.
func (m *MockAuthRepo) UpdateProfile(ctx context.Context, userID int, req *models.UpdateProfileRequest) (*models.User, error) {
	if m.UpdateProfileFunc != nil {
		return m.UpdateProfileFunc(ctx, userID, req)
	}
	return &models.User{ID: userID, Email: req.Email}, nil
}

//--------------------------------------------------------------------------------------|

// MockUserRepo provides a mock implementation of the user repository.
type MockUserRepo struct {
	GetByIDFunc func(ctx context.Context, id int) (*models.User, error)
}

// GetByID retrieves a user by their unique ID, using the mock function if defined.
func (m *MockUserRepo) GetByID(ctx context.Context, id int) (*models.User, error) {
	if m.GetByIDFunc != nil {
		return m.GetByIDFunc(ctx, id)
	}
	return &models.User{ID: id, Username: "testuser"}, nil
}
