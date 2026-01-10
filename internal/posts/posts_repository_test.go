// Package posts provides functionality for creating, editing, deleting,
// and managing forum posts with support for categories, likes/dislikes,
// and content moderation.
package posts

import (
	"context"
	"forum/internal/models"
	"forum/internal/testutil"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

//--------------------------------------------------------------------------------------|

// TestPostsRepository runs a comprehensive suite of tests for the repository layer.
func TestPostsRepository(t *testing.T) {
	db, cleanup := testutil.SetupTestDBWithData(t)
	defer cleanup()

	repo := NewRepository(db)
	ctx := context.Background()
	userID := testutil.TestUserID

	t.Run("Create and Get Post", func(t *testing.T) {
		title := "My first post"
		body := "Hello world"
		categoryIDs := []int{1, 2}

		// Test CreatePost
		post, err := repo.CreatePost(ctx, userID, true, title, body, categoryIDs, "")
		if err != nil {
			t.Fatalf("CreatePost() error = %v", err)
		}
		if post.Title != title || post.Body != body {
			t.Errorf("CreatePost() post = %+v, want title %s, body %s", post, title, body)
		}

		// Test GetPost
		found, err := repo.GetPost(ctx, post.ID, userID, models.RoleUser)
		if err != nil {
			t.Errorf("GetPost() error = %v", err)
		}
		if post != nil && found != nil && found.ID != post.ID {
			t.Errorf("GetPost() ID = %d, want %d", found.ID, post.ID)
		}
		if found != nil && len(found.Categories) != 2 {
			t.Errorf("GetPost() categories count = %d, want 2", len(found.Categories))
		}
	})

	t.Run("Vote and Filters", func(t *testing.T) {
		// Create a post
		post, err := repo.CreatePost(ctx, userID, true, "Title", "Body", []int{1}, "")
		if err != nil {
			t.Fatalf("Failed to create post for voting test: %v", err)
		}

		// Test Voting
		err = repo.Vote(ctx, userID, post.ID, models.TargetPost, 1) // Like
		if err != nil {
			t.Fatalf("Vote() error = %v", err)
		}

		// Verify Vote in GetPost
		found, _ := repo.GetPost(ctx, post.ID, userID, models.RoleUser)
		if found.Likes != 1 {
			t.Errorf("GetPost() likes = %d, want 1", found.Likes)
		}
		if found.UserLike == nil || *found.UserLike != 1 {
			t.Errorf("GetPost() UserLike = %v, want 1", found.UserLike)
		}

		// Test Filtering: GetPosts by "liked"
		posts, err := repo.GetPosts(ctx, userID, models.RoleUser, nil, "liked", 10, 0)
		if err != nil {
			t.Fatalf("GetPosts(liked) error = %v", err)
		}
		if len(posts) != 1 {
			t.Errorf("GetPosts(liked) count = %d, want 1", len(posts))
		}

		// Test Multi-category filtering
		posts, err = repo.GetPosts(ctx, userID, models.RoleUser, []int{1, 2}, "", 10, 0)
		if err != nil {
			t.Fatalf("GetPosts(multi-cat) error = %v", err)
		}
		if len(posts) == 0 {
			t.Errorf("GetPosts(multi-cat) count = 0, want > 0")
		}
	})

	t.Run("Moderation Flow", func(t *testing.T) {
		// Create a pending post
		p, _ := repo.CreatePost(ctx, userID, false, "Pending", "Body", []int{1}, "")

		pending, _ := repo.GetPendingPosts(ctx)
		if len(pending) != 1 {
			t.Errorf("GetPendingPosts() count = %d, want 1", len(pending))
		}

		// Approve
		err := repo.ApprovePost(ctx, p.ID)
		if err != nil {
			t.Fatalf("ApprovePost() error = %v", err)
		}

		found, _ := repo.GetPost(ctx, p.ID, userID, models.RoleUser)
		if !found.Approved {
			t.Error("Post should be approved")
		}
	})

	t.Run("Delete Post and Cascading", func(t *testing.T) {
		p, _ := repo.CreatePost(ctx, userID, true, "To Delete", "Body", []int{1}, "")

		err := repo.DeletePost(ctx, p.ID)
		if err != nil {
			t.Fatalf("DeletePost() error = %v", err)
		}

		_, err = repo.GetPost(ctx, p.ID, userID, models.RoleUser)
		if err == nil {
			t.Error("GetPost() should return error for deleted post")
		}
	})

	t.Run("Update Post", func(t *testing.T) {
		p, _ := repo.CreatePost(ctx, userID, true, "Old Title", "Old Body", []int{1}, "")
		err := repo.UpdatePost(ctx, p.ID, "New Title", "New Body content that is updated.", []int{2})
		if err != nil {
			t.Fatalf("UpdatePost() error = %v", err)
		}

		updated, _ := repo.GetPost(ctx, p.ID, userID, models.RoleUser)
		if updated.Title != "New Title" || updated.Body != "New Body content that is updated." {
			t.Errorf("UpdatePost() failed to update content")
		}
		if len(updated.Categories) != 1 || updated.Categories[0].ID != 2 {
			t.Errorf("UpdatePost() failed to update categories")
		}

		// Test UpdatePost with non-existent ID
		err = repo.UpdatePost(ctx, 999, "Title", "Body", []int{1})
		if err == nil {
			t.Error("UpdatePost() with non-existent ID should return error")
		}
	})

	t.Run("Reject Post", func(t *testing.T) {
		p, _ := repo.CreatePost(ctx, userID, false, "To Reject", "Body", []int{1}, "")
		err := repo.RejectPost(ctx, p.ID)
		if err != nil {
			t.Fatalf("RejectPost() error = %v", err)
		}

		found, _ := repo.GetPendingPosts(ctx)
		for _, post := range found {
			if post.ID == p.ID {
				t.Error("Rejected post should not be in pending list")
			}
		}
	})

	t.Run("GetPosts Filtering", func(t *testing.T) {
		// Clear posts for clean filtering test
		db.Exec("DELETE FROM posts")

		repo.CreatePost(ctx, 1, true, "User 1 Post", "Body", []int{1}, "")
		repo.CreatePost(ctx, 2, true, "User 2 Post", "Body", []int{2}, "")

		// Test filter=created
		posts, err := repo.GetPosts(ctx, 1, models.RoleUser, nil, "created", 10, 0)
		if err != nil {
			t.Fatalf("GetPosts(created) error = %v", err)
		}
		if len(posts) != 1 || posts[0].UserID != 1 {
			t.Errorf("GetPosts(created) count = %d, want 1 for userID 1", len(posts))
		}

		// Test with no posts
		db.Exec("DELETE FROM posts")
		posts, err = repo.GetPosts(ctx, 1, models.RoleUser, nil, "", 10, 0)
		if err != nil {
			t.Fatalf("GetPosts(empty) error = %v", err)
		}
		if len(posts) != 0 {
			t.Errorf("GetPosts(empty) count = %d, want 0", len(posts))
		}
	})

	t.Run("GetPosts Roles (Guest and Admin)", func(t *testing.T) {
		db.Exec("DELETE FROM posts")
		// 1. Approved post
		repo.CreatePost(ctx, 1, true, "Approved", "Body", nil, "")
		// 2. Pending post
		repo.CreatePost(ctx, 1, false, "Pending", "Body", nil, "")

		// Guest should only see Approved
		posts, err := repo.GetPosts(ctx, 0, "", nil, "", 10, 0)
		if err != nil {
			t.Fatalf("GetPosts(Guest) error = %v", err)
		}
		if len(posts) != 1 {
			t.Errorf("GetPosts(Guest) count = %d, want 1", len(posts))
		}

		// Regular User should see Approved + their own Pending (which they have 1 of here)
		posts, err = repo.GetPosts(ctx, 1, models.RoleUser, nil, "", 10, 0)
		if err != nil {
			t.Fatalf("GetPosts(User) error = %v", err)
		}
		if len(posts) != 2 {
			t.Errorf("GetPosts(User) count = %d, want 2", len(posts))
		}

		// Admin should see ALL (Approved + Pending)
		posts, err = repo.GetPosts(ctx, testutil.TestAdminID, models.RoleAdmin, nil, "", 10, 0)
		if err != nil {
			t.Errorf("GetPosts(Admin) error = %v", err)
		}
		if len(posts) != 2 {
			t.Errorf("GetPosts(Admin) count = %d, want 2", len(posts))
		}
	})

	t.Run("Post Comments", func(t *testing.T) {
		p, _ := repo.CreatePost(ctx, userID, true, "Title", "Body", []int{1}, "")
		db.Exec("INSERT INTO comments (user_id, post_id, body, approved) VALUES (?, ?, ?, ?)", userID, p.ID, "Test Comment", 1)

		comments, err := repo.GetPostComments(ctx, p.ID, userID, models.RoleUser)
		if err != nil {
			t.Fatalf("GetPostComments() error = %v", err)
		}
		if len(comments) != 1 {
			t.Errorf("GetPostComments() count = %d, want 1", len(comments))
		}
	})

	t.Run("Helpers", func(t *testing.T) {
		p, _ := repo.CreatePost(ctx, userID, true, "Title", "Body", []int{1}, "")

		authorID, err := repo.GetTargetAuthor(ctx, p.ID, models.TargetPost)
		if err != nil || authorID != userID {
			t.Errorf("GetTargetAuthor(post) = %d, err = %v; want %d", authorID, err, userID)
		}

		parentID, err := repo.GetParentPostID(ctx, p.ID, models.TargetPost)
		if err != nil || parentID != p.ID {
			t.Errorf("GetParentPostID(post) = %d, err = %v; want %d", parentID, err, p.ID)
		}

		// Comment helpers
		res, _ := db.Exec("INSERT INTO comments (user_id, post_id, body, approved) VALUES (?, ?, ?, ?)", userID, p.ID, "C", 1)
		cID, _ := res.LastInsertId()

		authorID, err = repo.GetTargetAuthor(ctx, int(cID), models.TargetComment)
		if err != nil || authorID != userID {
			t.Errorf("GetTargetAuthor(comment) = %d, err = %v; want %d", authorID, err, userID)
		}

		parentID, err = repo.GetParentPostID(ctx, int(cID), models.TargetComment)
		if err != nil || parentID != p.ID {
			t.Errorf("GetParentPostID(comment) = %d, err = %v; want %d", parentID, err, p.ID)
		}
	})

	t.Run("Error Paths", func(t *testing.T) {
		// GetPost non-existent
		_, err := repo.GetPost(ctx, 999, userID, models.RoleUser)
		if err == nil {
			t.Error("GetPost(999) should fail")
		}

		// GetPost privileged (Admin sees unapproved)
		p, _ := repo.CreatePost(ctx, userID, false, "Pending", "B", nil, "")
		found, err := repo.GetPost(ctx, p.ID, 999, models.RoleAdmin)
		if err != nil || found == nil {
			t.Errorf("Admin should see pending post, got err %v", err)
		}

		// GetPostComments privileged
		db.Exec("INSERT INTO comments (user_id, post_id, body, approved) VALUES (?, ?, ?, ?)", userID, p.ID, "Unapproved", 0)
		comments, _ := repo.GetPostComments(ctx, p.ID, 999, models.RoleAdmin)
		if len(comments) != 1 {
			t.Errorf("Admin should see unapproved comment, got %d", len(comments))
		}

		// Vote error paths
		err = repo.Vote(ctx, userID, 999, models.TargetPost, 1)
		if err == nil {
			t.Error("Vote for non-existent post should fail")
		}

		// Delete non-existent post
		err = repo.DeletePost(ctx, 999)
		if err != nil {
			t.Errorf("DeletePost for non-existent post should be idempotent (no error), got %v", err)
		}

		// Use a separate DB that we close
		errDB := testutil.SetupDB(t, testutil.UserSchema)
		errDB.Close()
		errRepo := NewRepository(errDB)

		_, err = errRepo.CreatePost(ctx, 1, true, "T", "B", []int{1}, "")
		if err == nil {
			t.Error("CreatePost should fail with closed DB")
		}
	})
}
