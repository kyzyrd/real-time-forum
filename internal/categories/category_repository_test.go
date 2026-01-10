// Package categories provides functionality for managing post categories
// including creation, listing, and assignment to posts.
package categories

import (
	"context"
	"testing"

	"forum/internal/testutil"

	_ "github.com/mattn/go-sqlite3"
)

//--------------------------------------------------------------------------------------|

// TestCategoryRepository verifies the behavior of the category repository,
// including category creation, retrieval, and handling of duplicates.
func TestCategoryRepository(t *testing.T) {
	db, cleanup := testutil.SetupTestDB(t)
	defer cleanup()
	repo := NewRepository(db)
	ctx := context.Background()

	t.Run("Create and Get Categories", func(t *testing.T) {
		cat, err := repo.CreateCategory(ctx, "General")
		if err != nil {
			t.Errorf("Failed to create category: %v", err)
		}
		if cat != nil && cat.Name != "General" {
			t.Errorf("Expected name 'General', got %v", cat.Name)
		}

		cats, err := repo.GetCategories(ctx)
		if err != nil {
			t.Errorf("Failed to get categories: %v", err)
		}
		if len(cats) != 1 {
			t.Errorf("Expected 1 category, got %v", len(cats))
		}
	})

	t.Run("Duplicate Category", func(t *testing.T) {
		_, err := repo.CreateCategory(ctx, "General")
		if err == nil {
			t.Errorf("Expected error for duplicate category, got nil")
		}
	})
}
