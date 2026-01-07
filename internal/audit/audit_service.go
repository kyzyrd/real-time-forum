package audit

import (
	"context"
	"forum/internal/models"
	"net/http"
)

//--------------------------------------------------------------------------------------|

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

//--------------------------------------------------------------------------------------|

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
