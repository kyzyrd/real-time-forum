package posts

import (
	"context"
	"forum/internal/models"
	"forum/internal/testutil"
	"net/http/httptest"
	"testing"
)

//--------------------------------------------------------------------------------------|

func TestUseCase_GetPosts(t *testing.T) {
	mockRepo := &testutil.MockPostsRepo{
		GetPostsFunc: func(ctx context.Context, userID int, role string, catIDs []int, filter string, limit, offset int) ([]models.Post, error) {
			return []models.Post{{ID: 1, Title: "Test Post"}}, nil
		},
	}
	mockCatRepo := &testutil.MockCategoriesRepo{
		GetCategoriesFunc: func(ctx context.Context) ([]models.Category, error) {
			return []models.Category{{ID: 1, Name: "Category 1"}}, nil
		},
	}

	uc := NewUseCase(mockRepo, mockCatRepo, nil, nil)
	posts, cats, selected, err := uc.GetPosts(context.Background(), 1, "user", []int{1}, "", 10, 0)

	if err != nil {
		t.Fatalf("Expected nil error, got %v", err)
	}
	if len(posts) != 1 || posts[0].Title != "Test Post" {
		t.Errorf("Expected 1 post with title 'Test Post', got %+v", posts)
	}
	if len(cats) != 1 || cats[0].Name != "Category 1" {
		t.Errorf("Expected 1 category, got %+v", cats)
	}
	if !selected[1] {
		t.Errorf("Expected category 1 to be selected")
	}
}

//--------------------------------------------------------------------------------------|

func TestUseCase_CreatePost(t *testing.T) {
	mockRepo := &testutil.MockPostsRepo{
		CreatePostFunc: func(ctx context.Context, userID int, isPrivileged bool, title, body string, catIDs []int, img string) (*models.Post, error) {
			return &models.Post{ID: 1, Title: title, Body: body}, nil
		},
	}
	uc := NewUseCase(mockRepo, nil, nil, nil)
	r := httptest.NewRequest("POST", "/posts/create", nil)

	post, err := uc.CreatePost(context.Background(), 1, "user", "Title", "Body", []int{1}, "", r)

	if err != nil {
		t.Fatalf("Expected nil error, got %v", err)
	}
	if post.Title != "Title" || post.Body != "Body" {
		t.Errorf("Post content mismatch: %+v", post)
	}
}

//--------------------------------------------------------------------------------------|

func TestUseCase_DeletePost_Permissions(t *testing.T) {
	mockRepo := &testutil.MockPostsRepo{
		GetPostFunc: func(ctx context.Context, postID, userID int, role string) (*models.Post, error) {
			return &models.Post{ID: postID, UserID: 100}, nil // Owned by user 100
		},
		DeletePostFunc: func(ctx context.Context, id int) error {
			return nil
		},
	}
	uc := NewUseCase(mockRepo, nil, nil, nil)
	r := httptest.NewRequest("POST", "/posts/delete", nil)

	// User 1 tries to delete user 100's post
	err := uc.DeletePost(context.Background(), 1, 1, "user", "user1", r)
	if err == nil || err.Error() != "forbidden" {
		t.Errorf("Expected 'forbidden' error, got %v", err)
	}

	// Admin tries to delete user 100's post
	err = uc.DeletePost(context.Background(), 1, 2, "admin", "admin", r)
	if err != nil {
		t.Errorf("Expected nil error for admin, got %v", err)
	}
}
