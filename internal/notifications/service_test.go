// Package notifications provides user notification functionality
// for likes, dislikes, and comments on user content.
package notifications

import (
	"context"
	"forum/internal/testutil"
	"testing"
)

//--------------------------------------------------------------------------------------|

type MockSignaller struct {
	SendToUserFunc func(userID int, data []byte)
}

func (m *MockSignaller) SendToUser(userID int, data []byte) {
	if m.SendToUserFunc != nil {
		m.SendToUserFunc(userID, data)
	}
}

//--------------------------------------------------------------------------------------|

func TestService_Notify(t *testing.T) {
	mockRepo := &testutil.MockNotificationsRepo{
		CreateNotificationFunc: func(ctx context.Context, userID, actorID int, targetType string, targetID int, notificationType string) error {
			return nil
		},
	}
	mockHub := &MockSignaller{
		SendToUserFunc: func(userID int, data []byte) {},
	}

	svc := NewService(mockRepo, mockHub)
	ctx := context.Background()

	t.Run("Notify Normal", func(t *testing.T) {
		svc.Notify(ctx, 1, 2, "user2", "post", 10, "like")
	})

	t.Run("Self Notification (Service level doesn't skip, it just creates)", func(t *testing.T) {
		svc.Notify(ctx, 1, 1, "user1", "post", 10, "like")
	})
}
