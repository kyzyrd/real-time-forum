// Package audit provides functionality for logging and retrieving administrative
// and user actions for accountability and security tracking.
package audit

import (
	"context"
	"forum/internal/models"
	"net/http"
)

//--------------------------------------------------------------------------------------|

// Service provides high-level methods for logging audit events.
type Service struct {
	repo Repository
}

// NewService creates a new instance of the audit service.
func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

//--------------------------------------------------------------------------------------|

// Log captures an audit event with detailed context including user ID, action type,
// target resource, details, and client IP address. It handles optional fields gracefully.
func (s *Service) Log(ctx context.Context, r *http.Request, userID int, action string, targetType string, targetID int, details string) {
	ip := getIP(r)
	entry := &models.AuditLog{
		UserID:     &userID,
		Action:     action,
		TargetType: &targetType,
		TargetID:   &targetID,
		Details:    &details,
		IPAddress:  &ip,
	}

	if userID == 0 {
		entry.UserID = nil
	}
	if targetType == "" {
		entry.TargetType = nil
	}
	if targetID == 0 {
		entry.TargetID = nil
	}
	if details == "" {
		entry.Details = nil
	}

	if s == nil || s.repo == nil {
		return
	}
	_ = s.repo.Log(ctx, entry)
}

//--------------------------------------------------------------------------------------|

// getIP extracts the client's IP address from the request, checking the X-Forwarded-For header first.
func getIP(r *http.Request) string {
	if r == nil {
		return ""
	}
	forwarded := r.Header.Get("X-Forwarded-For")
	if forwarded != "" {
		return forwarded
	}
	return r.RemoteAddr
}
