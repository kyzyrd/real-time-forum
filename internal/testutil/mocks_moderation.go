package testutil

import (
	"context"
	"forum/internal/models"
)

// MockNotificationsRepo provides a mock implementation of the notifications repository
type MockNotificationsRepo struct {
	CreateNotificationFunc   func(ctx context.Context, userID, actorID int, targetType string, targetID int, notificationType string) error
	GetUserNotificationsFunc func(ctx context.Context, userID, limit, offset int) ([]models.Notification, error)
	GetUnreadCountFunc       func(ctx context.Context, userID int) (int, error)
	MarkAsReadFunc           func(ctx context.Context, notificationID, userID int) error
	MarkAllAsReadFunc        func(ctx context.Context, userID int) error
}

func (m *MockNotificationsRepo) CreateNotification(ctx context.Context, userID, actorID int, targetType string, targetID int, notificationType string) error {
	if m.CreateNotificationFunc != nil {
		return m.CreateNotificationFunc(ctx, userID, actorID, targetType, targetID, notificationType)
	}
	return nil
}

func (m *MockNotificationsRepo) GetUserNotifications(ctx context.Context, userID, limit, offset int) ([]models.Notification, error) {
	if m.GetUserNotificationsFunc != nil {
		return m.GetUserNotificationsFunc(ctx, userID, limit, offset)
	}
	return nil, nil
}

func (m *MockNotificationsRepo) GetUnreadCount(ctx context.Context, userID int) (int, error) {
	if m.GetUnreadCountFunc != nil {
		return m.GetUnreadCountFunc(ctx, userID)
	}
	return 0, nil
}

func (m *MockNotificationsRepo) MarkAsRead(ctx context.Context, notificationID, userID int) error {
	if m.MarkAsReadFunc != nil {
		return m.MarkAsReadFunc(ctx, notificationID, userID)
	}
	return nil
}

func (m *MockNotificationsRepo) MarkAllAsRead(ctx context.Context, userID int) error {
	if m.MarkAllAsReadFunc != nil {
		return m.MarkAllAsReadFunc(ctx, userID)
	}
	return nil
}

// MockAdminRepo provides a mock implementation of the admin repository
type MockAdminRepo struct {
	GetPendingModRequestsFunc func(ctx context.Context) ([]models.ModeratorRequest, error)
	GetPendingReportsFunc     func(ctx context.Context) ([]models.Report, error)
	UpdateUserRoleFunc        func(ctx context.Context, userID int, role string) error
	ResolveModRequestFunc     func(ctx context.Context, userID int, status string) error
	ResolveReportFunc         func(ctx context.Context, reportID int, status string) error
}

func (m *MockAdminRepo) GetPendingModRequests(ctx context.Context) ([]models.ModeratorRequest, error) {
	if m.GetPendingModRequestsFunc != nil {
		return m.GetPendingModRequestsFunc(ctx)
	}
	return nil, nil
}

func (m *MockAdminRepo) GetPendingReports(ctx context.Context) ([]models.Report, error) {
	if m.GetPendingReportsFunc != nil {
		return m.GetPendingReportsFunc(ctx)
	}
	return nil, nil
}

func (m *MockAdminRepo) UpdateUserRole(ctx context.Context, userID int, role string) error {
	if m.UpdateUserRoleFunc != nil {
		return m.UpdateUserRoleFunc(ctx, userID, role)
	}
	return nil
}

func (m *MockAdminRepo) ResolveModRequest(ctx context.Context, userID int, status string) error {
	if m.ResolveModRequestFunc != nil {
		return m.ResolveModRequestFunc(ctx, userID, status)
	}
	return nil
}

func (m *MockAdminRepo) ResolveReport(ctx context.Context, reportID int, status string) error {
	if m.ResolveReportFunc != nil {
		return m.ResolveReportFunc(ctx, reportID, status)
	}
	return nil
}

// MockModeratorRepo provides a mock implementation of the moderator repository
type MockModeratorRepo struct {
	CreateModRequestFunc func(ctx context.Context, userID int) error
	CreateReportFunc     func(ctx context.Context, reporterID, targetID int, targetType, reason, description string) error
}

func (m *MockModeratorRepo) CreateModRequest(ctx context.Context, userID int) error {
	if m.CreateModRequestFunc != nil {
		return m.CreateModRequestFunc(ctx, userID)
	}
	return nil
}

func (m *MockModeratorRepo) CreateReport(ctx context.Context, reporterID, targetID int, targetType, reason, description string) error {
	if m.CreateReportFunc != nil {
		return m.CreateReportFunc(ctx, reporterID, targetID, targetType, reason, description)
	}
	return nil
}

// MockAuditRepo provides a mock implementation of the audit repository
type MockAuditRepo struct {
	LogFunc     func(ctx context.Context, entry *models.AuditLog) error
	GetLogsFunc func(ctx context.Context, limit, offset int) ([]models.AuditLog, error)
}

func (m *MockAuditRepo) Log(ctx context.Context, entry *models.AuditLog) error {
	if m.LogFunc != nil {
		return m.LogFunc(ctx, entry)
	}
	return nil
}

func (m *MockAuditRepo) GetLogs(ctx context.Context, limit, offset int) ([]models.AuditLog, error) {
	if m.GetLogsFunc != nil {
		return m.GetLogsFunc(ctx, limit, offset)
	}
	return nil, nil
}
