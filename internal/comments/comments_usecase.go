// Package comments provides functionality for creating, managing,
// and moderating user comments with support for nested replies
// and depth limitations.
package comments

import (
	"context"
	"errors"
	"forum/internal/audit"
	"forum/internal/auth"
	"forum/internal/models"
	"forum/internal/notifications"
	"forum/internal/posts"
	"net/http"
	"strconv"
)

//--------------------------------------------------------------------------------------|

// UseCase defines the business logic for the comments module.
type UseCase interface {
	// CreateComment processes user input to create a new comment, conducting privilege checks and logging.
	CreateComment(ctx context.Context, userID, postID int, role, body string, parentID *int, r *http.Request) error
	// DeleteComment manages comment deletion, ensuring authorization and audit logging.
	DeleteComment(ctx context.Context, commentID, userID int, role, username string, r *http.Request) error
}

//--------------------------------------------------------------------------------------|

type service struct {
	repo                Repository
	postsRepo           posts.Repository
	notificationService *notifications.Service
	audit               *audit.Service
}

// NewUseCase creates a new instance of the comments usecase.
func NewUseCase(repo Repository, postsRepo posts.Repository, notif *notifications.Service, audit *audit.Service) UseCase {
	return &service{
		repo:                repo,
		postsRepo:           postsRepo,
		notificationService: notif,
		audit:               audit,
	}
}

//--------------------------------------------------------------------------------------|

// CreateComment business logic for adding a new comment.
func (s *service) CreateComment(ctx context.Context, userID, postID int, role, body string, parentID *int, r *http.Request) error {
	isPrivileged := role == models.RoleModerator || role == models.RoleAdmin
	if err := s.repo.CreateComment(ctx, userID, postID, isPrivileged, body, parentID); err != nil {
		return err
	}

	s.audit.Log(ctx, r, userID, "create_comment", "comment", 0, "Comment created on post "+strconv.Itoa(postID))

	// Create notification for the post author
	post, err := s.postsRepo.GetPost(ctx, postID, 0, "")
	if err == nil && post.UserID > 0 {
		username := "" // We'll need to pass this from the handler
		if r != nil {
			identity := models.GetIdentity(r.Context())
			if identity != nil {
				username = identity.Username
			}
		}
		s.notificationService.Notify(ctx, post.UserID, userID, username, models.TargetPost, postID, models.NotificationTypeComment)
	}

	return nil
}

//--------------------------------------------------------------------------------------|

// DeleteComment business logic for removing a comment.
func (s *service) DeleteComment(ctx context.Context, commentID, userID int, role, username string, r *http.Request) error {
	comment, err := s.repo.GetComment(ctx, commentID)
	if err != nil {
		return err
	}

	identity := &models.UserIdentity{ID: userID, Role: role, Username: username}
	if !auth.CanManageContent(identity, comment.UserID) {
		return errors.New("forbidden")
	}

	_, err = s.repo.DeleteComment(ctx, commentID)
	if err != nil {
		return err
	}

	s.audit.Log(ctx, r, userID, "delete_comment", "comment", commentID, "Comment deleted")
	return nil
}
