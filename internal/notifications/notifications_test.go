// Package notifications provides user notification functionality
// for likes, dislikes, and comments on user content.
package notifications

import (
	"context"
	"testing"

	"forum/internal/models"
	"forum/internal/testutil"

	_ "github.com/mattn/go-sqlite3"
)

//--------------------------------------------------------------------------------------|

func TestNotificationsRepository(t *testing.T) {
	db, cleanup := testutil.SetupTestDBWithData(t)
	defer cleanup()
	repo := NewRepository(db)
	ctx := context.Background()

	t.Run("Create and Get Notifications", func(t *testing.T) {
		err := repo.CreateNotification(ctx, testutil.TestUserID, testutil.TestUserID2, models.TargetPost, testutil.TestPostID, models.NotificationTypeComment)
		if err != nil {
			t.Errorf("Failed to create notification: %v", err)
		}

		// Self-notification (should be ignored by logic or at least tested if enabled)
		err = repo.CreateNotification(ctx, testutil.TestUserID2, testutil.TestUserID2, models.TargetPost, testutil.TestPostID+1, models.NotificationTypeComment)
		if err != nil {
			t.Errorf("CreateNotification error: %v", err)
		}

		notes, err := repo.GetUserNotifications(ctx, testutil.TestUserID, 10, 0)
		if err != nil {
			t.Errorf("Failed to get notifications: %v", err)
		}

		if len(notes) != 1 {
			t.Errorf("Expected 1 notification, got %v", len(notes))
		}

		if notes[0].ActorUsername != "user2" { // from SetupTestDBWithData
			t.Errorf("Expected actor_username 'user2', got %v", notes[0].ActorUsername)
		}

		count, _ := repo.GetUnreadCount(ctx, testutil.TestUserID)
		if count != 1 {
			t.Errorf("Expected unread count 1, got %v", count)
		}
	})

	t.Run("Mark as Read", func(t *testing.T) {
		notes, _ := repo.GetUserNotifications(ctx, testutil.TestUserID, 1, 0)
		if len(notes) == 0 {
			t.Fatal("No notifications found to mark as read")
		}
		noteID := notes[0].ID

		err := repo.MarkAsRead(ctx, noteID, testutil.TestUserID)
		if err != nil {
			t.Errorf("Failed to mark as read: %v", err)
		}

		count, _ := repo.GetUnreadCount(ctx, testutil.TestUserID)
		if count != 0 {
			t.Errorf("Expected unread count 0, got %v", count)
		}
	})

	t.Run("Mark All as Read", func(t *testing.T) {
		repo.CreateNotification(ctx, testutil.TestUserID, testutil.TestUserID2, models.TargetPost, testutil.TestPostID, models.NotificationTypeLike)
		repo.CreateNotification(ctx, testutil.TestUserID, testutil.TestUserID2, models.TargetPost, testutil.TestPostID, models.NotificationTypeLike)

		count, _ := repo.GetUnreadCount(ctx, testutil.TestUserID)
		if count != 2 {
			t.Errorf("Expected 2 unread notifications, got %v", count)
		}

		err := repo.MarkAllAsRead(ctx, testutil.TestUserID)
		if err != nil {
			t.Errorf("Failed to mark all as read: %v", err)
		}

		count, _ = repo.GetUnreadCount(ctx, testutil.TestUserID)
		if count != 0 {
			t.Errorf("Expected 0 unread after mark all, got %v", count)
		}
	})
}
