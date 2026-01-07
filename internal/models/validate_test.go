package models

import (
	"strings"
	"testing"
)

//--------------------------------------------------------------------------------------|

func TestRegisterRequest_Validate(t *testing.T) {
	tests := []struct {
		name    string
		request RegisterRequest
		wantErr bool
	}{
		{"Valid request", RegisterRequest{Email: "test@example.com", Username: "user1", Password: "Password123!"}, false},
		{"Invalid email", RegisterRequest{Email: "invalid", Username: "user1", Password: "Password123!"}, true},
		{"Empty email", RegisterRequest{Email: "", Username: "user1", Password: "Password123!"}, true},
		{"Short username", RegisterRequest{Email: "test@example.com", Username: "u", Password: "Password123!"}, true},
		{"Empty username", RegisterRequest{Email: "test@example.com", Username: "", Password: "Password123!"}, true},
		{"Short password", RegisterRequest{Email: "test@example.com", Username: "user1", Password: "123"}, true},
		{"Empty password", RegisterRequest{Email: "test@example.com", Username: "user1", Password: ""}, true},
		{"Password missing symbol", RegisterRequest{Email: "test@example.com", Username: "user1", Password: "Password123"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.request.Validate(); (err != nil) != tt.wantErr {
				t.Errorf("RegisterRequest.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

//--------------------------------------------------------------------------------------|

func TestUpdateProfileRequest_Validate(t *testing.T) {
	tests := []struct {
		name    string
		request UpdateProfileRequest
		wantErr bool
	}{
		{"Valid request (no password change)", UpdateProfileRequest{Email: "test@example.com"}, false},
		{"Valid request (with password change)", UpdateProfileRequest{Email: "test@example.com", Password: "NewPassword123!"}, false},
		{"Invalid email", UpdateProfileRequest{Email: "invalid"}, true},
		{"Short password", UpdateProfileRequest{Email: "test@example.com", Password: "123"}, true},
		{"Password missing symbol", UpdateProfileRequest{Email: "test@example.com", Password: "NewPassword123"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.request.Validate(); (err != nil) != tt.wantErr {
				t.Errorf("UpdateProfileRequest.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

//--------------------------------------------------------------------------------------|

func TestPost_Validate(t *testing.T) {
	tests := []struct {
		name    string
		post    Post
		wantErr bool
	}{
		{"Valid post", Post{Title: "Valid Title", Body: "Valid body content."}, false},
		{"Empty title", Post{Title: "", Body: "Valid body content."}, true},
		{"Empty body", Post{Title: "Valid Title", Body: ""}, true},
		{"Whitespace title", Post{Title: "  ", Body: "Valid body content."}, true},
		{"Long title", Post{Title: strings.Repeat("a", 201), Body: "Valid body content."}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.post.Validate(); (err != nil) != tt.wantErr {
				t.Errorf("Post.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

//--------------------------------------------------------------------------------------|

func TestComment_Validate(t *testing.T) {
	tests := []struct {
		name    string
		comment Comment
		wantErr bool
	}{
		{"Valid comment", Comment{Body: "Valid comment."}, false},
		{"Empty body", Comment{Body: ""}, true},
		{"Whitespace body", Comment{Body: "   "}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.comment.Validate(); (err != nil) != tt.wantErr {
				t.Errorf("Comment.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
