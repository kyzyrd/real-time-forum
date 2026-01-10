// Package admin provides administrative functionality for managing
// the forum including content moderation, user role management,
// and handling moderator requests.
package admin

import (
	"context"
	"testing"

	"forum/internal/models"
	"forum/internal/testutil"

	_ "github.com/mattn/go-sqlite3"
)

//--------------------------------------------------------------------------------------|

// TestAdminRepository performs integration tests on the SQL repository implementation,
// verifying CRUD operations for roles, moderator requests, and reports.
func TestAdminRepository(t *testing.T) {
	db, cleanup := testutil.SetupTestDBWithData(t)
	defer cleanup()
	repo := NewRepository(db)
	ctx := context.Background()

	t.Run("Update User Role", func(t *testing.T) {
		err := repo.UpdateUserRole(ctx, testutil.TestUserID, models.RoleModerator)
		if err != nil {
			t.Errorf("Failed to update role: %v", err)
		}

		var role string
		db.QueryRow(`SELECT role FROM users WHERE id = ?`, testutil.TestUserID).Scan(&role)
		if role != models.RoleModerator {
			t.Errorf("Expected role 'moderator', got %v", role)
		}
	})

	t.Run("Moderator Requests", func(t *testing.T) {
		db.Exec(`INSERT INTO moderator_requests (user_id) VALUES (?)`, testutil.TestUserID)

		reqs, err := repo.GetPendingModRequests(ctx)
		if err != nil {
			t.Errorf("Failed to get mod requests: %v", err)
		}
		if len(reqs) != 1 {
			t.Errorf("Expected 1 req, got %v", len(reqs))
		}

		err = repo.ResolveModRequest(ctx, testutil.TestUserID, "approved")
		if err != nil {
			t.Errorf("Failed to resolve mod request: %v", err)
		}
	})

	t.Run("Reports", func(t *testing.T) {
		db.Exec(`INSERT INTO reports (reporter_id, target_type, target_id, reason, description) VALUES (?, ?, ?, ?, ?)`,
			testutil.TestUserID, "post", testutil.TestPostID, "irrelevant", "desc")

		reps, err := repo.GetPendingReports(ctx)
		if err != nil {
			t.Errorf("Failed to get reports: %v", err)
		}
		if len(reps) != 1 {
			t.Errorf("Expected 1 report, got %v", len(reps))
		}

		err = repo.ResolveReport(ctx, reps[0].ID, "resolved")
		if err != nil {
			t.Errorf("Failed to resolve report: %v", err)
		}
	})
}
