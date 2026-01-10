// Package admin provides administrative functionality for managing
// the forum including content moderation, user role management,
// and handling moderator requests.
package admin

import (
	"context"
	"forum/internal/audit"
	"forum/internal/comments"
	"forum/internal/models"
	"forum/internal/posts"
	"net/http"
)

//--------------------------------------------------------------------------------------|

// UseCase defines the business logic for the admin module.
type UseCase interface {
	// GetDashboard retrieves aggregated data for the admin dashboard (posts, comments, reports).
	GetDashboard(ctx context.Context, userRole string) (map[string]any, error)
	// PromoteUser handles the promotion of a user to moderator status.
	PromoteUser(ctx context.Context, targetUserID, actorID int, r *http.Request) error
	// ApprovePost approves a post and logs the action.
	ApprovePost(ctx context.Context, postID, actorID int, r *http.Request) error
	// RejectPost marks a post as rejected (hides it) and logs the action.
	RejectPost(ctx context.Context, postID, actorID int, r *http.Request) error
	// ApproveComment approves a comment and logs the action.
	ApproveComment(ctx context.Context, commentID, actorID int, r *http.Request) error
	// RejectComment marks a comment as rejected (hides it) and logs the action.
	RejectComment(ctx context.Context, commentID, actorID int, r *http.Request) error
	// ResolveReport handles the resolution of a content report (accept/dismiss) and logs it.
	ResolveReport(ctx context.Context, reportID int, action string, targetType string, targetID, actorID int, r *http.Request) error
}

//--------------------------------------------------------------------------------------|

type service struct {
	repo         Repository
	postsRepo    posts.Repository
	commentsRepo comments.Repository
	audit        *audit.Service
}

// NewUseCase creates a new instance of the admin usecase.
func NewUseCase(repo Repository, postsRepo posts.Repository, commentsRepo comments.Repository, audit *audit.Service) UseCase {
	return &service{
		repo:         repo,
		postsRepo:    postsRepo,
		commentsRepo: commentsRepo,
		audit:        audit,
	}
}

//--------------------------------------------------------------------------------------|

// GetDashboard retrieves aggregated data for the admin dashboard (posts, comments, reports).
func (s *service) GetDashboard(ctx context.Context, userRole string) (map[string]any, error) {
	var requests []models.ModeratorRequest
	var err error

	if userRole == models.RoleAdmin {
		requests, err = s.repo.GetPendingModRequests(ctx)
		if err != nil {
			return nil, err
		}
	}

	reports, err := s.repo.GetPendingReports(ctx)
	if err != nil {
		return nil, err
	}

	pendingPosts, err := s.postsRepo.GetPendingPosts(ctx)
	if err != nil {
		return nil, err
	}

	pendingComments, err := s.commentsRepo.GetPendingComments(ctx)
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"requests":         requests,
		"reports":          reports,
		"pending_posts":    pendingPosts,
		"pending_comments": pendingComments,
	}, nil
}

//--------------------------------------------------------------------------------------|

// PromoteUser handles the promotion of a user to moderator status.
func (s *service) PromoteUser(ctx context.Context, targetUserID, actorID int, r *http.Request) error {
	err := s.repo.UpdateUserRole(ctx, targetUserID, models.RoleModerator)
	if err != nil {
		return err
	}

	// Attempt to resolve mod request, but don't fail if it doesn't exist
	_ = s.repo.ResolveModRequest(ctx, targetUserID, models.StatusApproved)

	s.audit.Log(ctx, r, actorID, "promote_user", "user", targetUserID, "User promoted to moderator")
	return nil
}

//--------------------------------------------------------------------------------------|

// ApprovePost approves a post and logs the action.
func (s *service) ApprovePost(ctx context.Context, postID, actorID int, r *http.Request) error {
	if err := s.postsRepo.ApprovePost(ctx, postID); err != nil {
		return err
	}
	s.audit.Log(ctx, r, actorID, "moderate_content", "post", postID, "Moderator action on content")
	return nil
}

//--------------------------------------------------------------------------------------|

// RejectPost marks a post as rejected (hides it) and logs the action.
func (s *service) RejectPost(ctx context.Context, postID, actorID int, r *http.Request) error {
	if err := s.postsRepo.RejectPost(ctx, postID); err != nil {
		return err
	}
	s.audit.Log(ctx, r, actorID, "moderate_content", "post", postID, "Moderator action on content")
	return nil
}

//--------------------------------------------------------------------------------------|

// ApproveComment approves a comment and logs the action.
func (s *service) ApproveComment(ctx context.Context, commentID, actorID int, r *http.Request) error {
	if err := s.commentsRepo.ApproveComment(ctx, commentID); err != nil {
		return err
	}
	s.audit.Log(ctx, r, actorID, "moderate_content", "comment", commentID, "Moderator action on content")
	return nil
}

//--------------------------------------------------------------------------------------|

// RejectComment marks a comment as rejected (hides it) and logs the action.
func (s *service) RejectComment(ctx context.Context, commentID, actorID int, r *http.Request) error {
	if err := s.commentsRepo.RejectComment(ctx, commentID); err != nil {
		return err
	}
	s.audit.Log(ctx, r, actorID, "moderate_content", "comment", commentID, "Moderator action on content")
	return nil
}

//--------------------------------------------------------------------------------------|

// ResolveReport handles the resolution of a content report (accept/dismiss) and logs it.
func (s *service) ResolveReport(ctx context.Context, reportID int, action string, targetType string, targetID, actorID int, r *http.Request) error {
	status := models.ReportStatusDismissed
	if action == "accept" {
		status = models.ReportStatusResolved

		// If accepted, also reject the reported content
		if targetType == models.TargetPost {
			_ = s.postsRepo.RejectPost(ctx, targetID)
		} else if targetType == models.TargetComment {
			_ = s.commentsRepo.RejectComment(ctx, targetID)
		}
	}

	if err := s.repo.ResolveReport(ctx, reportID, status); err != nil {
		return err
	}

	s.audit.Log(ctx, r, actorID, "resolve_report", "report", reportID, "Report resolved with status: "+status)
	return nil
}
