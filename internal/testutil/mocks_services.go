package testutil

import (
	"context"
	"io"
)

//--------------------------------------------------------------------------------------|

// MockAuditService provides a mock implementation of the audit service
type MockAuditService struct {
	LogFunc func(ctx context.Context, userID *int, ip, action, targetType string, targetID *int, details string)
}

func (m *MockAuditService) Log(ctx context.Context, userID *int, ip, action, targetType string, targetID *int, details string) {
	if m.LogFunc != nil {
		m.LogFunc(ctx, userID, ip, action, targetType, targetID, details)
	}
}

//--------------------------------------------------------------------------------------|

// MockNotificationService provides a mock implementation of the notification service
type MockNotificationService struct {
	NotifyFunc func(ctx context.Context, userID, actorID int, actorName, targetType string, targetID int, notificationType string)
}

func (m *MockNotificationService) Notify(ctx context.Context, userID, actorID int, actorName, targetType string, targetID int, notificationType string) {
	if m.NotifyFunc != nil {
		m.NotifyFunc(ctx, userID, actorID, actorName, targetType, targetID, notificationType)
	}
}

//--------------------------------------------------------------------------------------|

// MockStorage provides a mock implementation of the storage interface
type MockStorage struct {
	SaveFunc   func(ctx context.Context, filename string, content io.Reader) (string, error)
	DeleteFunc func(ctx context.Context, path string) error
}

func (m *MockStorage) Save(ctx context.Context, filename string, content io.Reader) (string, error) {
	if m.SaveFunc != nil {
		return m.SaveFunc(ctx, filename, content)
	}
	return "/static/uploads/" + filename, nil
}

func (m *MockStorage) Delete(ctx context.Context, path string) error {
	if m.DeleteFunc != nil {
		return m.DeleteFunc(ctx, path)
	}
	return nil
}
