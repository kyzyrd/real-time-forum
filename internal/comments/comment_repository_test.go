// Package comments provides functionality for creating, managing,
// and moderating user comments with support for nested replies
// and depth limitations.
package comments

import (
	"context"
	"forum/internal/models"
	"forum/internal/testutil"
	"strings"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

//--------------------------------------------------------------------------------------|

// TestCommentRepository verifies the functionality of the comment repository, including
// CRUD operations, nesting support, and moderation workflow.
func TestCommentRepository(t *testing.T) {
	db, cleanup := testutil.SetupTestDBWithData(t)
	defer cleanup()

	repo := NewRepository(db)
	ctx := context.Background()
	userID := testutil.TestUserID
	postID := testutil.TestPostID

	t.Run("Create and Get Comment", func(t *testing.T) {
		body := "This is a comment"

		// Test CreateComment
		err := repo.CreateComment(ctx, userID, postID, true, body, nil)
		if err != nil {
			t.Errorf("CreateComment() error = %v", err)
		}

		// Test GetPendingComments (should be empty because we passed isPrivileged=true)
		pending, _ := repo.GetPendingComments(ctx)
		if len(pending) != 0 {
			t.Errorf("GetPendingComments() count = %d, want 0", len(pending))
		}

		// Get the comment we just created
		var commentID int
		db.QueryRow("SELECT id FROM comments WHERE body = ?", body).Scan(&commentID)
		if commentID == 0 {
			t.Fatal("Comment not found in database")
		}

		c, err := repo.GetComment(ctx, commentID)
		if err != nil {
			t.Errorf("GetComment() error = %v", err)
		}
		if c != nil && c.Body != body {
			t.Errorf("GetComment() body = %s, want %s", c.Body, body)
		}
	})

	t.Run("Nested Comments", func(t *testing.T) {
		var parentID int
		db.QueryRow("SELECT id FROM comments LIMIT 1").Scan(&parentID)
		if parentID == 0 {
			t.Fatal("Parent comment not found")
		}
		body := "This is a nested comment"

		// Test CreateComment (nested)
		err := repo.CreateComment(ctx, userID, postID, true, body, &parentID)
		if err != nil {
			t.Errorf("CreateComment(nested) error = %v", err)
		}

		var nestedID int
		db.QueryRow("SELECT id FROM comments WHERE body = ?", body).Scan(&nestedID)

		c, _ := repo.GetComment(ctx, nestedID)
		if c == nil || c.ParentID == nil || *c.ParentID != parentID || c.Depth != 1 {
			t.Errorf("Nested comment: ParentID = %v, Depth = %d; want ParentID %d, Depth 1", c.ParentID, c.Depth, parentID)
		}
	})

	t.Run("Moderation Flow", func(t *testing.T) {
		// Create a pending comment
		err := repo.CreateComment(ctx, userID, postID, false, "Pending", nil)
		if err != nil {
			t.Fatalf("CreateComment(pending) error = %v", err)
		}

		pending, _ := repo.GetPendingComments(ctx)
		if len(pending) != 1 {
			t.Errorf("GetPendingComments() count = %d, want 1", len(pending))
		}

		commentID := pending[0].ID

		// Approve
		err = repo.ApproveComment(ctx, commentID)
		if err != nil {
			t.Fatalf("ApproveComment() error = %v", err)
		}

		c, _ := repo.GetComment(ctx, commentID)
		if !c.Approved {
			t.Error("Comment should be approved")
		}
	})

	t.Run("Delete Comment", func(t *testing.T) {
		var commentID int
		db.QueryRow("SELECT id FROM comments WHERE body = 'This is a nested comment'").Scan(&commentID)

		postIDFromDelete, err := repo.DeleteComment(ctx, commentID)
		if err != nil {
			t.Errorf("DeleteComment() error = %v", err)
		}
		if postIDFromDelete != postID {
			t.Errorf("DeleteComment() postID = %d, want %d", postIDFromDelete, postID)
		}

		_, err = repo.GetComment(ctx, commentID)
		if err == nil {
			t.Error("GetComment() should return error for deleted comment")
		}
	})

	t.Run("Reject Comment", func(t *testing.T) {
		repo.CreateComment(ctx, userID, postID, false, "To Reject", nil)
		pending, _ := repo.GetPendingComments(ctx)
		commentID := 0
		for _, c := range pending {
			if c.Body == "To Reject" {
				commentID = c.ID
			}
		}

		err := repo.RejectComment(ctx, commentID)
		if err != nil {
			t.Fatalf("RejectComment() error = %v", err)
		}

		c, _ := repo.GetComment(ctx, commentID)
		if c.Approved {
			t.Error("Comment should not be approved")
		}
		if c.ApprovalStatus != models.StatusRejected {
			t.Errorf("Status = %s, want %s", c.ApprovalStatus, models.StatusRejected)
		}
	})
}

//--------------------------------------------------------------------------------------|

// TestCommentRepository_Errors verifies error handling for edge cases such as
// non-existent parents, foreign key violations, and missing comments.
func TestCommentRepository_Errors(t *testing.T) {
	db, cleanup := testutil.SetupTestDBWithData(t)
	defer cleanup()
	repo := NewRepository(db)
	ctx := context.Background()

	t.Run("Parent Not Found", func(t *testing.T) {
		pID := 999
		err := repo.CreateComment(ctx, testutil.TestUserID, testutil.TestPostID, false, "Test", &pID)
		if err != models.ErrParentCommentNotFound {
			t.Errorf("Expected ErrParentCommentNotFound, got %v", err)
		}
	})

	t.Run("Foreign Key Post Not Found", func(t *testing.T) {
		err := repo.CreateComment(ctx, testutil.TestUserID, 999, false, "Test", nil)
		if err == nil || !IsForeignKeyError(err) {
			t.Errorf("Expected foreign key error, got %v", err)
		}
	})

	t.Run("Comment Not Found", func(t *testing.T) {
		_, err := repo.GetComment(ctx, 999)
		if err != models.ErrCommentNotFound {
			t.Errorf("Expected ErrCommentNotFound, got %v", err)
		}
	})

	t.Run("Delete Comment Not Found", func(t *testing.T) {
		_, err := repo.DeleteComment(ctx, 999)
		if err != models.ErrCommentNotFound {
			t.Errorf("Expected ErrCommentNotFound, got %v", err)
		}
	})
}

//--------------------------------------------------------------------------------------|

func IsForeignKeyError(err error) bool {
	if err == nil {
		return false
	}
	return err == models.ErrForeignKeyConstraint || (err.Error() != "" && (contains(err.Error(), "FOREIGN KEY") || contains(err.Error(), "constraint failed")))
}

//--------------------------------------------------------------------------------------|

func contains(s, substr string) bool {
	return strings.Contains(s, substr)
}
