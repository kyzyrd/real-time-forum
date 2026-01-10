// Package posts provides functionality for creating, editing, deleting,
// and managing forum posts with support for categories, likes/dislikes,
// and content moderation.
package posts

import (
	"context"
	"forum/internal/models"
	"forum/internal/testutil"
	"net/http/httptest"
	"testing"
)

//--------------------------------------------------------------------------------------|

// TestUseCase_GetPosts verifies the business logic for retrieving posts, including
// coordinate retrieval of categories and selection state.
func TestUseCase_GetPosts(t *testing.T) {
	mockRepo := &testutil.MockPostsRepo{
		GetPostsFunc: func(ctx context.Context, userID int, role string, catIDs []int, filter string, limit, offset int) ([]models.Post, error) {
			return []models.Post{{ID: testutil.TestPostID, Title: "Test Post", UserID: testutil.TestUserID}}, nil
		},
	}
	mockCatRepo := &testutil.MockCategoriesRepo{
		GetCategoriesFunc: func(ctx context.Context) ([]models.Category, error) {
			return []models.Category{{ID: testutil.TestCategoryID, Name: testutil.TestCategoryName}}, nil
		},
	}

	uc := NewUseCase(mockRepo, mockCatRepo, nil, nil, &testutil.MockStorage{})
	posts, cats, selected, err := uc.GetPosts(context.Background(), testutil.TestUserID, models.RoleUser, []int{testutil.TestCategoryID}, "", 10, 0)

	if err != nil {
		t.Fatalf("Expected nil error, got %v", err)
	}
	if len(posts) != 1 || posts[0].Title != "Test Post" {
		t.Errorf("Expected 1 post with title 'Test Post', got %+v", posts)
	}
	if len(cats) != 1 || cats[0].Name != testutil.TestCategoryName {
		t.Errorf("Expected 1 category with name '%s', got %+v", testutil.TestCategoryName, cats)
	}
	if !selected[testutil.TestCategoryID] {
		t.Errorf("Expected category %d to be selected", testutil.TestCategoryID)
	}
}

//--------------------------------------------------------------------------------------|

// TestUseCase_CreatePost tests the post creation flow.
func TestUseCase_CreatePost(t *testing.T) {
	mockRepo := &testutil.MockPostsRepo{
		CreatePostFunc: func(ctx context.Context, userID int, isPrivileged bool, title, body string, catIDs []int, img string) (*models.Post, error) {
			return &models.Post{ID: testutil.TestPostID, Title: title, Body: body}, nil
		},
	}
	uc := NewUseCase(mockRepo, nil, nil, nil, &testutil.MockStorage{})
	r := httptest.NewRequest("POST", "/posts/create", nil)

	post, err := uc.CreatePost(context.Background(), testutil.TestUserID, models.RoleUser, "Title", "Body", []int{testutil.TestCategoryID}, "", r)

	if err != nil {
		t.Fatalf("Expected nil error, got %v", err)
	}
	if post.Title != "Title" || post.Body != "Body" {
		t.Errorf("Post content mismatch: %+v", post)
	}
}

//--------------------------------------------------------------------------------------|

// TestUseCase_DeletePost_Permissions ensures that only the post owner or an admin
// can delete a post.
func TestUseCase_DeletePost_Permissions(t *testing.T) {
	mockRepo := &testutil.MockPostsRepo{
		GetPostFunc: func(ctx context.Context, postID, userID int, role string) (*models.Post, error) {
			return &models.Post{ID: postID, UserID: testutil.TestUserID2}, nil // Owned by user 2
		},
		DeletePostFunc: func(ctx context.Context, id int) error {
			return nil
		},
	}
	uc := NewUseCase(mockRepo, nil, nil, nil, &testutil.MockStorage{})
	r := httptest.NewRequest("POST", "/posts/delete", nil)

	// User 1 tries to delete user 2's post
	err := uc.DeletePost(context.Background(), testutil.TestPostID, testutil.TestUserID, models.RoleUser, testutil.ValidTestUsername, r)
	if err == nil || err.Error() != "forbidden" {
		t.Errorf("Expected 'forbidden' error, got %v", err)
	}

	// Admin tries to delete user 2's post
	err = uc.DeletePost(context.Background(), testutil.TestPostID, testutil.TestAdminID, models.RoleAdmin, "admin", r)
	if err != nil {
		t.Errorf("Expected nil error for admin, got %v", err)
	}
}
