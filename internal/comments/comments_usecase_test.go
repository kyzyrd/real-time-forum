// Package comments provides functionality for creating, managing,
// and moderating user comments with support for nested replies
// and depth limitations.
package comments

import (
	"context"
	"errors"
	"forum/internal/audit"
	"forum/internal/models"
	"forum/internal/notifications"
	"forum/internal/testutil"
	"net/http/httptest"
	"testing"
)

//--------------------------------------------------------------------------------------|

// TestUseCase_CreateComment verifies the comment creation logic, including
// permission handling for regular users vs moderators and repository interactions.
func TestUseCase_CreateComment(t *testing.T) {
	t.Run("Success - Regular User", func(t *testing.T) {
		mockRepo := &testutil.MockCommentsRepo{
			CreateCommentFunc: func(ctx context.Context, userID, postID int, isPrivileged bool, body string, parentID *int) error {
				if isPrivileged {
					t.Error("Expected isPrivileged to be false for regular user")
				}
				return nil
			},
		}
		mockPosts := &testutil.MockPostsRepo{
			GetPostFunc: func(ctx context.Context, postID, userID int, role string) (*models.Post, error) {
				return &models.Post{ID: testutil.TestPostID, UserID: testutil.TestUserID2}, nil
			},
		}
		mockNotif := &testutil.MockNotificationsRepo{}
		mockAudit := &testutil.MockAuditRepo{}

		uc := NewUseCase(mockRepo, mockPosts, notifications.NewService(mockNotif, nil), audit.NewService(mockAudit))

		err := uc.CreateComment(context.Background(), testutil.TestUserID, testutil.TestPostID, models.RoleUser, "Test comment", nil, httptest.NewRequest("POST", "/", nil))
		if err != nil {
			t.Errorf("CreateComment failed: %v", err)
		}
	})

	t.Run("Success - Moderator (Privileged)", func(t *testing.T) {
		mockRepo := &testutil.MockCommentsRepo{
			CreateCommentFunc: func(ctx context.Context, userID, postID int, isPrivileged bool, body string, parentID *int) error {
				if !isPrivileged {
					t.Error("Expected isPrivileged to be true for moderator")
				}
				return nil
			},
		}
		mockPosts := &testutil.MockPostsRepo{
			GetPostFunc: func(ctx context.Context, postID, userID int, role string) (*models.Post, error) {
				return &models.Post{ID: 1, UserID: 2}, nil
			},
		}

		uc := NewUseCase(mockRepo, mockPosts, notifications.NewService(&testutil.MockNotificationsRepo{}, nil), audit.NewService(&testutil.MockAuditRepo{}))

		err := uc.CreateComment(context.Background(), testutil.TestUserID, testutil.TestPostID, models.RoleModerator, "Test comment", nil, httptest.NewRequest("POST", "/", nil))
		if err != nil {
			t.Errorf("CreateComment failed: %v", err)
		}
	})

	t.Run("Repository Error", func(t *testing.T) {
		mockRepo := &testutil.MockCommentsRepo{
			CreateCommentFunc: func(ctx context.Context, userID, postID int, isPrivileged bool, body string, parentID *int) error {
				return errors.New("db error")
			},
		}

		uc := NewUseCase(mockRepo, nil, nil, nil)

		err := uc.CreateComment(context.Background(), testutil.TestUserID, testutil.TestPostID, models.RoleUser, "Test comment", nil, nil)
		if err == nil {
			t.Error("Expected error, got nil")
		}
	})
}

//--------------------------------------------------------------------------------------|

// TestUseCase_DeleteComment checks the authorization rules for comment deletion,
// ensuring only owners, admins, or moderators can delete comments.
func TestUseCase_DeleteComment(t *testing.T) {
	t.Run("Success - Owner", func(t *testing.T) {
		mockRepo := &testutil.MockCommentsRepo{
			GetCommentFunc: func(ctx context.Context, id int) (*models.Comment, error) {
				return &models.Comment{ID: testutil.TestCommentID, UserID: testutil.TestUserID}, nil
			},
			DeleteCommentFunc: func(ctx context.Context, id int) (int, error) {
				return testutil.TestPostID, nil
			},
		}

		uc := NewUseCase(mockRepo, nil, nil, audit.NewService(&testutil.MockAuditRepo{}))

		err := uc.DeleteComment(context.Background(), testutil.TestCommentID, testutil.TestUserID, models.RoleUser, testutil.ValidTestUsername, httptest.NewRequest("DELETE", "/", nil))
		if err != nil {
			t.Errorf("DeleteComment failed: %v", err)
		}
	})

	t.Run("Success - Admin", func(t *testing.T) {
		mockRepo := &testutil.MockCommentsRepo{
			GetCommentFunc: func(ctx context.Context, id int) (*models.Comment, error) {
				return &models.Comment{ID: testutil.TestCommentID, UserID: testutil.TestUserID2}, nil
			},
			DeleteCommentFunc: func(ctx context.Context, id int) (int, error) {
				return testutil.TestPostID, nil
			},
		}

		uc := NewUseCase(mockRepo, nil, nil, audit.NewService(&testutil.MockAuditRepo{}))

		err := uc.DeleteComment(context.Background(), testutil.TestCommentID, testutil.TestAdminID, models.RoleAdmin, "admin", httptest.NewRequest("DELETE", "/", nil))
		if err != nil {
			t.Errorf("DeleteComment failed: %v", err)
		}
	})

	t.Run("Forbidden - Not Owner", func(t *testing.T) {
		mockRepo := &testutil.MockCommentsRepo{
			GetCommentFunc: func(ctx context.Context, id int) (*models.Comment, error) {
				return &models.Comment{ID: testutil.TestCommentID, UserID: testutil.TestUserID2}, nil
			},
		}

		uc := NewUseCase(mockRepo, nil, nil, nil)

		err := uc.DeleteComment(context.Background(), testutil.TestCommentID, testutil.TestUserID, models.RoleUser, testutil.ValidTestUsername, nil)
		if err == nil {
			t.Error("Expected forbidden error, got nil")
		}
		if err.Error() != "forbidden" {
			t.Errorf("Expected 'forbidden' error, got: %v", err)
		}
	})

	t.Run("Comment Not Found", func(t *testing.T) {
		mockRepo := &testutil.MockCommentsRepo{
			GetCommentFunc: func(ctx context.Context, id int) (*models.Comment, error) {
				return nil, errors.New("not found")
			},
		}

		uc := NewUseCase(mockRepo, nil, nil, nil)

		err := uc.DeleteComment(context.Background(), 999, 1, models.RoleUser, "testuser", nil)
		if err == nil {
			t.Error("Expected error, got nil")
		}
	})
}
