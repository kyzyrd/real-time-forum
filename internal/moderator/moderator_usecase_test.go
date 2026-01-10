// Package moderator provides functionality for handling moderator requests
// and managing moderator-specific features.
package moderator

import (
	"context"
	"errors"
	"forum/internal/audit"
	"forum/internal/testutil"
	"net/http/httptest"
	"testing"
)

//--------------------------------------------------------------------------------------|

func TestUseCase_RequestModerator(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		mockRepo := &testutil.MockModeratorRepo{
			CreateModRequestFunc: func(ctx context.Context, userID int) error {
				return nil
			},
		}
		mockAudit := audit.NewService(&testutil.MockAuditRepo{})

		uc := NewUseCase(mockRepo, mockAudit)

		err := uc.RequestModerator(context.Background(), testutil.TestUserID, httptest.NewRequest("POST", "/", nil))
		if err != nil {
			t.Errorf("RequestModerator failed: %v", err)
		}
	})

	t.Run("Repository Error", func(t *testing.T) {
		mockRepo := &testutil.MockModeratorRepo{
			CreateModRequestFunc: func(ctx context.Context, userID int) error {
				return errors.New("duplicate request")
			},
		}

		uc := NewUseCase(mockRepo, nil)

		err := uc.RequestModerator(context.Background(), testutil.TestUserID, nil)
		if err == nil {
			t.Error("Expected error, got nil")
		}
	})
}

//--------------------------------------------------------------------------------------|

func TestUseCase_ReportContent(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		mockRepo := &testutil.MockModeratorRepo{
			CreateReportFunc: func(ctx context.Context, reporterID, targetID int, targetType, reason, description string) error {
				return nil
			},
		}
		mockAudit := audit.NewService(&testutil.MockAuditRepo{})

		uc := NewUseCase(mockRepo, mockAudit)

		err := uc.ReportContent(context.Background(), testutil.TestUserID, "post", testutil.TestPostID, "spam", httptest.NewRequest("POST", "/", nil))
		if err != nil {
			t.Errorf("ReportContent failed: %v", err)
		}
	})

	t.Run("Repository Error", func(t *testing.T) {
		mockRepo := &testutil.MockModeratorRepo{
			CreateReportFunc: func(ctx context.Context, reporterID, targetID int, targetType, reason, description string) error {
				return errors.New("db error")
			},
		}

		uc := NewUseCase(mockRepo, nil)

		err := uc.ReportContent(context.Background(), testutil.TestUserID, "post", testutil.TestPostID, "spam", nil)
		if err == nil {
			t.Error("Expected error, got nil")
		}
	})
}
