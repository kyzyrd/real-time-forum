// Package moderator provides functionality for handling moderator requests
// and managing moderator-specific features.
package moderator

import (
	"context"
	"forum/internal/audit"
	"net/http"
)

//--------------------------------------------------------------------------------------|

// UseCase defines the business logic for the moderator module.
type UseCase interface {
	RequestModerator(ctx context.Context, userID int, r *http.Request) error
	ReportContent(ctx context.Context, reporterID int, targetType string, targetID int, reason string, r *http.Request) error
}

//--------------------------------------------------------------------------------------|

type service struct {
	repo  Repository
	audit *audit.Service
}

// NewUseCase creates a new instance of the moderator usecase.
func NewUseCase(repo Repository, audit *audit.Service) UseCase {
	return &service{
		repo:  repo,
		audit: audit,
	}
}

//--------------------------------------------------------------------------------------|

func (s *service) RequestModerator(ctx context.Context, userID int, r *http.Request) error {
	if err := s.repo.CreateModRequest(ctx, userID); err != nil {
		return err
	}

	s.audit.Log(ctx, r, userID, "request_moderator", "user", userID, "User requested moderator role")
	return nil
}

//--------------------------------------------------------------------------------------|

func (s *service) ReportContent(ctx context.Context, reporterID int, targetType string, targetID int, reason string, r *http.Request) error {
	// Split reason back into reason and description if needed
	// For now, we'll just pass the combined reason as both
	if err := s.repo.CreateReport(ctx, reporterID, targetID, targetType, reason, ""); err != nil {
		return err
	}

	s.audit.Log(ctx, r, reporterID, "report_content", targetType, targetID, "Content reported: "+reason)
	return nil
}
