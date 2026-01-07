package testutil

import (
	"context"
	"forum/internal/models"
)

// MockAuthRepo provides a mock implementation of the auth repository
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

func (m *MockAuthRepo) Register(ctx context.Context, email, username, password string, age int, gender, firstName, lastName string) (*models.User, error) {
	if m.RegisterFunc != nil {
		return m.RegisterFunc(ctx, email, username, password, age, gender, firstName, lastName)
	}
	return &models.User{ID: 1, Email: email, Username: username}, nil
}

func (m *MockAuthRepo) Login(ctx context.Context, email, password string) (*models.User, error) {
	if m.LoginFunc != nil {
		return m.LoginFunc(ctx, email, password)
	}
	return &models.User{ID: 1, Role: models.RoleUser}, nil
}

func (m *MockAuthRepo) GetByOAuthID(ctx context.Context, provider, oauthID string) (*models.User, error) {
	if m.GetByOAuthIDFunc != nil {
		return m.GetByOAuthIDFunc(ctx, provider, oauthID)
	}
	return nil, nil
}

func (m *MockAuthRepo) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	if m.GetByEmailFunc != nil {
		return m.GetByEmailFunc(ctx, email)
	}
	return nil, nil
}

func (m *MockAuthRepo) GetByID(ctx context.Context, id int) (*models.User, error) {
	if m.GetByIDFunc != nil {
		return m.GetByIDFunc(ctx, id)
	}
	return &models.User{ID: id}, nil
}

func (m *MockAuthRepo) LinkOAuth(ctx context.Context, userID int, provider, oauthID string) error {
	if m.LinkOAuthFunc != nil {
		return m.LinkOAuthFunc(ctx, userID, provider, oauthID)
	}
	return nil
}

func (m *MockAuthRepo) CreateOAuthUser(ctx context.Context, username, email, provider, oauthID string) (*models.User, error) {
	if m.CreateOAuthUserFunc != nil {
		return m.CreateOAuthUserFunc(ctx, username, email, provider, oauthID)
	}
	return &models.User{ID: 1, Username: username, Email: email}, nil
}

func (m *MockAuthRepo) UpdateProfile(ctx context.Context, userID int, req *models.UpdateProfileRequest) (*models.User, error) {
	if m.UpdateProfileFunc != nil {
		return m.UpdateProfileFunc(ctx, userID, req)
	}
	return &models.User{ID: userID, Email: req.Email}, nil
}

// MockUserRepo provides a mock implementation of the user repository
type MockUserRepo struct {
	GetByIDFunc func(ctx context.Context, id int) (*models.User, error)
}

func (m *MockUserRepo) GetByID(ctx context.Context, id int) (*models.User, error) {
	if m.GetByIDFunc != nil {
		return m.GetByIDFunc(ctx, id)
	}
	return &models.User{ID: id, Username: "testuser"}, nil
}
