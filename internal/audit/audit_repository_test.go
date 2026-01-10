// Package audit provides functionality for logging and retrieving administrative
// and user actions for accountability and security tracking.
package audit

import (
	"context"
	"forum/internal/models"
	"forum/internal/testutil"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

//--------------------------------------------------------------------------------------|

// TestSqlRepository_Log verifies that audit logs are correctly persisted to the database.
func TestSqlRepository_Log(t *testing.T) {
	db, cleanup := testutil.SetupTestDBWithData(t)
	defer cleanup()

	repo := NewRepository(db)
	ctx := context.Background()

	userID := testutil.TestUserID
	action := "test_action"
	targetType := "post"
	targetID := testutil.TestPostID
	details := "test details"
	ip := "127.0.0.1"

	entry := &models.AuditLog{
		UserID:     &userID,
		Action:     action,
		TargetType: &targetType,
		TargetID:   &targetID,
		Details:    &details,
		IPAddress:  &ip,
	}

	err := repo.Log(ctx, entry)
	if err != nil {
		t.Errorf("Log() error = %v", err)
	}

	// Verify persistence
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM audit_logs").Scan(&count)
	if err != nil {
		t.Errorf("failed to query count: %v", err)
	}
	if count != 1 {
		t.Errorf("expected 1 log entry, got %d", count)
	}
}

//--------------------------------------------------------------------------------------|

// TestSqlRepository_GetLogs confirms the pagination and retrieval logic for audit logs.
func TestSqlRepository_GetLogs(t *testing.T) {
	db, cleanup := testutil.SetupTestDB(t)
	defer cleanup()

	repo := NewRepository(db)
	ctx := context.Background()

	// Seed some logs
	for i := 1; i <= 5; i++ {
		action := "action"
		_ = repo.Log(ctx, &models.AuditLog{Action: action})
	}

	t.Run("Pagination", func(t *testing.T) {
		logs, err := repo.GetLogs(ctx, 2, 0)
		if err != nil {
			t.Errorf("GetLogs() error = %v", err)
		}
		if len(logs) != 2 {
			t.Errorf("expected 2 logs, got %d", len(logs))
		}
	})

	t.Run("Offset", func(t *testing.T) {
		logs, err := repo.GetLogs(ctx, 2, 4)
		if err != nil {
			t.Errorf("GetLogs() error = %v", err)
		}
		if len(logs) != 1 {
			t.Errorf("expected 1 log, got %d", len(logs))
		}
	})
}
