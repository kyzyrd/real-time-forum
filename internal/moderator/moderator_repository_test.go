// Package moderator provides functionality for handling moderator requests
// and managing moderator-specific features.
package moderator

import (
	"context"
	"testing"

	"forum/internal/testutil"

	_ "github.com/mattn/go-sqlite3"
)

//--------------------------------------------------------------------------------------|

func TestModeratorRepository(t *testing.T) {
	db, cleanup := testutil.SetupTestDBWithData(t)
	defer cleanup()
	repo := NewRepository(db)
	ctx := context.Background()

	t.Run("Create Moderator Request", func(t *testing.T) {
		err := repo.CreateModRequest(ctx, testutil.TestUserID)
		if err != nil {
			t.Errorf("CreateModRequest error: %v", err)
		}

		var count int
		db.QueryRow(`SELECT COUNT(*) FROM moderator_requests WHERE user_id = ?`, testutil.TestUserID).Scan(&count)
		if count != 1 {
			t.Errorf("Expected 1 mod request, got %v", count)
		}
	})

	t.Run("Create Report", func(t *testing.T) {
		err := repo.CreateReport(ctx, testutil.TestUserID, testutil.TestPostID, "post", "irrelevant", "bad content")
		if err != nil {
			t.Errorf("CreateReport error: %v", err)
		}

		var count int
		db.QueryRow(`SELECT COUNT(*) FROM reports WHERE reporter_id = ?`, testutil.TestUserID).Scan(&count)
		if count != 1 {
			t.Errorf("Expected 1 report, got %v", count)
		}
	})
}
