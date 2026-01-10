// Package testutil provides helper functions and data for testing the forum application,
// including database setup, mocks, and common constants.
package testutil

import (
	"context"
	"io"
)

//--------------------------------------------------------------------------------------|

// MockAuditService provides a mock implementation of the audit service for testing.
type MockAuditService struct {
	LogFunc func(ctx context.Context, userID *int, ip, action, targetType string, targetID *int, details string)
}

// Log mocks logging an audit event.
func (m *MockAuditService) Log(ctx context.Context, userID *int, ip, action, targetType string, targetID *int, details string) {
	if m.LogFunc != nil {
		m.LogFunc(ctx, userID, ip, action, targetType, targetID, details)
	}
}

//--------------------------------------------------------------------------------------|

// MockNotificationService provides a mock implementation of the notification service for testing.
type MockNotificationService struct {
	NotifyFunc func(ctx context.Context, userID, actorID int, actorName, targetType string, targetID int, notificationType string)
}

// Notify mocks sending a notification.
func (m *MockNotificationService) Notify(ctx context.Context, userID, actorID int, actorName, targetType string, targetID int, notificationType string) {
	if m.NotifyFunc != nil {
		m.NotifyFunc(ctx, userID, actorID, actorName, targetType, targetID, notificationType)
	}
}

//--------------------------------------------------------------------------------------|

// MockStorage provides a mock implementation of the storage interface for testing.
type MockStorage struct {
	SaveFunc   func(ctx context.Context, filename string, content io.Reader) (string, error)
	DeleteFunc func(ctx context.Context, path string) error
}

// Save mocks saving a file to storage.
func (m *MockStorage) Save(ctx context.Context, filename string, content io.Reader) (string, error) {
	if m.SaveFunc != nil {
		return m.SaveFunc(ctx, filename, content)
	}
	return "/static/uploads/" + filename, nil
}

// Delete mocks deleting a file from storage.
func (m *MockStorage) Delete(ctx context.Context, path string) error {
	if m.DeleteFunc != nil {
		return m.DeleteFunc(ctx, path)
	}
	return nil
}
