package testutil

import (
	"context"
)

// MockAuditService provides a mock implementation of the audit service
type MockAuditService struct {
	LogFunc func(ctx context.Context, userID *int, ip, action, targetType string, targetID *int, details string)
}

func (m *MockAuditService) Log(ctx context.Context, userID *int, ip, action, targetType string, targetID *int, details string) {
	if m.LogFunc != nil {
		m.LogFunc(ctx, userID, ip, action, targetType, targetID, details)
	}
}

// MockNotificationService provides a mock implementation of the notification service
type MockNotificationService struct {
	NotifyFunc func(ctx context.Context, userID, actorID int, actorName, targetType string, targetID int, notificationType string)
}

func (m *MockNotificationService) Notify(ctx context.Context, userID, actorID int, actorName, targetType string, targetID int, notificationType string) {
	if m.NotifyFunc != nil {
		m.NotifyFunc(ctx, userID, actorID, actorName, targetType, targetID, notificationType)
	}
}
