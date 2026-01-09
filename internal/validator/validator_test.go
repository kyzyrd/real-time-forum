package validator

import (
	"errors"
	"forum/internal/models"
	"strings"
	"testing"
)

//--------------------------------------------------------------------------------------|

func TestValidateEmail(t *testing.T) {
	tests := []struct {
		name    string
		email   string
		wantErr error
	}{
		{"Valid email", "test@example.com", nil},
		{"Empty email", "", models.ErrInvalidEmail},
		{"No @ symbol", "invalidemail", models.ErrInvalidEmail},
		{"No domain", "test@", models.ErrInvalidEmail},
		{"Multiple @ symbols", "test@extra@example.com", models.ErrInvalidEmail},
		{"Too long", string(make([]rune, 255)), models.ErrInvalidEmail},
		{"Invalid characters", "test!@example.com", models.ErrInvalidEmail},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateEmail(tt.email)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("ValidateEmail() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

//--------------------------------------------------------------------------------------|

func TestValidateUsername(t *testing.T) {
	tests := []struct {
		name     string
		username string
		wantErr  error
	}{
		{"Valid username", "johndoe", nil},
		{"Valid with hyphen", "john-doe", nil},
		{"Valid with underscore", "john_doe", nil},
		{"Too short", "jo", models.ErrUsernameLength},
		{"Too long", "thisusernameistoolong", models.ErrUsernameLength},
		{"Invalid characters", "john doe", models.ErrUsernameFormat},
		{"Special characters", "john@doe", models.ErrUsernameFormat},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateUsername(tt.username)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("ValidateUsername() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

//--------------------------------------------------------------------------------------|

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  error
	}{
		{"Valid password", "Password123!", nil},
		{"Too short", "Pass1!", models.ErrPasswordLength},
		{"No lowercase", "PASSWORD123!", models.ErrPasswordComplexity},
		{"No uppercase", "password123!", models.ErrPasswordComplexity},
		{"No digit", "Password!", models.ErrPasswordComplexity},
		{"No symbol", "Password123", models.ErrPasswordComplexity},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePassword(tt.password)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("ValidatePassword() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

//--------------------------------------------------------------------------------------|

func TestValidateRegister(t *testing.T) {
	tests := []struct {
		name    string
		request models.RegisterRequest
		wantErr bool
	}{
		{"Valid request", models.RegisterRequest{Email: "test@example.com", Username: "user1", Password: "Password123!"}, false},
		{"Invalid email", models.RegisterRequest{Email: "invalid", Username: "user1", Password: "Password123!"}, true},
		{"Empty email", models.RegisterRequest{Email: "", Username: "user1", Password: "Password123!"}, true},
		{"Short username", models.RegisterRequest{Email: "test@example.com", Username: "u", Password: "Password123!"}, true},
		{"Empty username", models.RegisterRequest{Email: "test@example.com", Username: "", Password: "Password123!"}, true},
		{"Short password", models.RegisterRequest{Email: "test@example.com", Username: "user1", Password: "123"}, true},
		{"Empty password", models.RegisterRequest{Email: "test@example.com", Username: "user1", Password: ""}, true},
		{"Password missing symbol", models.RegisterRequest{Email: "test@example.com", Username: "user1", Password: "Password123"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := ValidateRegister(&tt.request); (err != nil) != tt.wantErr {
				t.Errorf("ValidateRegister() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

//--------------------------------------------------------------------------------------|

func TestValidatePost(t *testing.T) {
	tests := []struct {
		name    string
		post    models.Post
		wantErr bool
	}{
		{"Valid post", models.Post{Title: "Valid Title", Body: "Valid body content."}, false},
		{"Empty title", models.Post{Title: "", Body: "Valid body content."}, true},
		{"Empty body", models.Post{Title: "Valid Title", Body: ""}, true},
		{"Whitespace title", models.Post{Title: "  ", Body: "Valid body content."}, true},
		{"Long title", models.Post{Title: strings.Repeat("a", 201), Body: "Valid body content."}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := ValidatePost(&tt.post); (err != nil) != tt.wantErr {
				t.Errorf("ValidatePost() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
