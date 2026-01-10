// Package admin provides administrative functionality for managing
// the forum including content moderation, user role management,
// and handling moderator requests.
package admin

import (
	"context"
	"errors"
	"forum/internal/audit"
	"forum/internal/models"
	"forum/internal/testutil"
	"net/http/httptest"
	"testing"
)

//--------------------------------------------------------------------------------------|

// TestUseCase_GetDashboard verifies that the dashboard data is correctly aggregated
// based on the user's role (admin vs moderator).
func TestUseCase_GetDashboard(t *testing.T) {
	t.Run("Success - Admin Role", func(t *testing.T) {
		mockRepo := &testutil.MockAdminRepo{
			GetPendingModRequestsFunc: func(ctx context.Context) ([]models.ModeratorRequest, error) {
				return []models.ModeratorRequest{{UserID: testutil.TestUserID}}, nil
			},
			GetPendingReportsFunc: func(ctx context.Context) ([]models.Report, error) {
				return []models.Report{{ID: 1}}, nil
			},
		}
		mockPosts := &testutil.MockPostsRepo{
			GetPendingPostsFunc: func(ctx context.Context) ([]models.Post, error) {
				return []models.Post{{ID: testutil.TestPostID}}, nil
			},
		}
		mockComments := &testutil.MockCommentsRepo{
			GetPendingCommentsFunc: func(ctx context.Context) ([]models.Comment, error) {
				return []models.Comment{{ID: testutil.TestCommentID}}, nil
			},
		}

		uc := NewUseCase(mockRepo, mockPosts, mockComments, nil)

		data, err := uc.GetDashboard(context.Background(), models.RoleAdmin)
		if err != nil {
			t.Errorf("GetDashboard failed: %v", err)
		}
		if data == nil {
			t.Error("Expected dashboard data, got nil")
		}
		if data["requests"] == nil {
			t.Error("Expected requests in dashboard data")
		}
	})

	t.Run("Success - Moderator Role (No Requests)", func(t *testing.T) {
		mockRepo := &testutil.MockAdminRepo{
			GetPendingReportsFunc: func(ctx context.Context) ([]models.Report, error) {
				return []models.Report{}, nil
			},
		}
		mockPosts := &testutil.MockPostsRepo{
			GetPendingPostsFunc: func(ctx context.Context) ([]models.Post, error) {
				return []models.Post{}, nil
			},
		}
		mockComments := &testutil.MockCommentsRepo{
			GetPendingCommentsFunc: func(ctx context.Context) ([]models.Comment, error) {
				return []models.Comment{}, nil
			},
		}

		uc := NewUseCase(mockRepo, mockPosts, mockComments, nil)

		data, err := uc.GetDashboard(context.Background(), models.RoleModerator)
		if err != nil {
			t.Errorf("GetDashboard failed: %v", err)
		}
		// Moderators shouldn't see mod requests
		requests, ok := data["requests"].([]models.ModeratorRequest)
		if ok && len(requests) > 0 {
			t.Error("Moderator should not see pending mod requests")
		}
	})
}

//--------------------------------------------------------------------------------------|

// TestUseCase_PromoteUser tests the business logic for promoting a user,
// ensuring that the repository update is called and the audit log is recorded.
func TestUseCase_PromoteUser(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		mockRepo := &testutil.MockAdminRepo{
			UpdateUserRoleFunc: func(ctx context.Context, userID int, role string) error {
				if role != models.RoleModerator {
					t.Errorf("Expected role to be moderator, got %s", role)
				}
				return nil
			},
			ResolveModRequestFunc: func(ctx context.Context, userID int, status string) error {
				return nil
			},
		}
		mockAudit := audit.NewService(&testutil.MockAuditRepo{})

		uc := NewUseCase(mockRepo, nil, nil, mockAudit)

		err := uc.PromoteUser(context.Background(), testutil.TestUserID, testutil.TestAdminID, httptest.NewRequest("POST", "/", nil))
		if err != nil {
			t.Errorf("PromoteUser failed: %v", err)
		}
	})

	t.Run("Repository Error", func(t *testing.T) {
		mockRepo := &testutil.MockAdminRepo{
			UpdateUserRoleFunc: func(ctx context.Context, userID int, role string) error {
				return errors.New("db error")
			},
		}

		uc := NewUseCase(mockRepo, nil, nil, nil)

		err := uc.PromoteUser(context.Background(), 1, 2, nil)
		if err == nil {
			t.Error("Expected error, got nil")
		}
	})
}

//--------------------------------------------------------------------------------------|

// TestUseCase_ApprovePost verifies that the ApprovePost method delegates
// correctly to the repository and logs the action.
func TestUseCase_ApprovePost(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		mockPosts := &testutil.MockPostsRepo{
			ApprovePostFunc: func(ctx context.Context, postID int) error {
				return nil
			},
		}
		mockAudit := audit.NewService(&testutil.MockAuditRepo{})

		uc := NewUseCase(nil, mockPosts, nil, mockAudit)

		err := uc.ApprovePost(context.Background(), testutil.TestPostID, testutil.TestAdminID, httptest.NewRequest("POST", "/", nil))
		if err != nil {
			t.Errorf("ApprovePost failed: %v", err)
		}
	})
}

//--------------------------------------------------------------------------------------|

// TestUseCase_RejectPost verifies that the RejectPost method delegates
// correctly to the repository and logs the action.
func TestUseCase_RejectPost(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		mockPosts := &testutil.MockPostsRepo{
			RejectPostFunc: func(ctx context.Context, postID int) error {
				return nil
			},
		}
		mockAudit := audit.NewService(&testutil.MockAuditRepo{})

		uc := NewUseCase(nil, mockPosts, nil, mockAudit)

		err := uc.RejectPost(context.Background(), testutil.TestPostID, testutil.TestAdminID, httptest.NewRequest("POST", "/", nil))
		if err != nil {
			t.Errorf("RejectPost failed: %v", err)
		}
	})
}

//--------------------------------------------------------------------------------------|

// TestUseCase_ResolveReport checks the logic for resolving reports,
// distinguishing between dismissal and acceptance (with content removal).
func TestUseCase_ResolveReport(t *testing.T) {
	t.Run("Dismiss Report", func(t *testing.T) {
		mockRepo := &testutil.MockAdminRepo{
			ResolveReportFunc: func(ctx context.Context, reportID int, status string) error {
				if status != models.ReportStatusDismissed {
					t.Errorf("Expected status to be dismissed, got %s", status)
				}
				return nil
			},
		}
		mockAudit := audit.NewService(&testutil.MockAuditRepo{})

		uc := NewUseCase(mockRepo, nil, nil, mockAudit)

		err := uc.ResolveReport(context.Background(), 1, "dismiss", "", 0, testutil.TestAdminID, httptest.NewRequest("POST", "/", nil))
		if err != nil {
			t.Errorf("ResolveReport failed: %v", err)
		}
	})

	t.Run("Accept Report - Reject Post", func(t *testing.T) {
		mockRepo := &testutil.MockAdminRepo{
			ResolveReportFunc: func(ctx context.Context, reportID int, status string) error {
				if status != models.ReportStatusResolved {
					t.Errorf("Expected status to be resolved, got %s", status)
				}
				return nil
			},
		}
		mockPosts := &testutil.MockPostsRepo{
			RejectPostFunc: func(ctx context.Context, postID int) error {
				return nil
			},
		}
		mockAudit := audit.NewService(&testutil.MockAuditRepo{})

		uc := NewUseCase(mockRepo, mockPosts, nil, mockAudit)

		err := uc.ResolveReport(context.Background(), 1, "accept", models.TargetPost, testutil.TestPostID, testutil.TestAdminID, httptest.NewRequest("POST", "/", nil))
		if err != nil {
			t.Errorf("ResolveReport failed: %v", err)
		}
	})

	t.Run("Accept Report - Reject Comment", func(t *testing.T) {
		mockRepo := &testutil.MockAdminRepo{
			ResolveReportFunc: func(ctx context.Context, reportID int, status string) error {
				return nil
			},
		}
		mockComments := &testutil.MockCommentsRepo{
			RejectCommentFunc: func(ctx context.Context, commentID int) error {
				return nil
			},
		}
		mockAudit := audit.NewService(&testutil.MockAuditRepo{})

		uc := NewUseCase(mockRepo, nil, mockComments, mockAudit)

		err := uc.ResolveReport(context.Background(), 1, "accept", models.TargetComment, testutil.TestCommentID, testutil.TestAdminID, httptest.NewRequest("POST", "/", nil))
		if err != nil {
			t.Errorf("ResolveReport failed: %v", err)
		}
	})
}
