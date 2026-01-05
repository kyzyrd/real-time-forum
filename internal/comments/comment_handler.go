// Package comments provides functionality for creating, managing,
// and moderating user comments with support for nested replies
// and depth limitations.
package comments

import (
	"errors"
	"log"
	"net/http"

	"forum/internal/auth"
	"forum/internal/models"
	"forum/internal/notifications"
	"forum/internal/posts"
	"forum/internal/validator"
	"forum/internal/web"
)

//--------------------------------------------------------------------------------------|

type Handler struct {
	Repo                Repository
	PostsRepo           posts.Repository
	NotificationService *notifications.Service
}

//--------------------------------------------------------------------------------------|

// Create handles the creation of a new comment on a post.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) error {
	identity := models.GetIdentity(r.Context())

	var req struct {
		PostID   int    `json:"post_id"`
		Body     string `json:"body"`
		ParentID *int   `json:"parent_id,omitempty"`
	}

	if err := web.ParseJSON(r, &req); err != nil {
		return err
	}

	postID := req.PostID
	body := req.Body
	parentID := req.ParentID

	// Validate post ID
	if postID == 0 {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid post ID")}
	}

	// Validate comment body
	if err := validator.ValidateCommentBody(body); err != nil {
		return web.StatusError{Code: http.StatusBadRequest, Err: err}
	}

	isPrivileged := identity.Role == models.RoleModerator || identity.Role == models.RoleAdmin
	if err := h.Repo.CreateComment(r.Context(), identity.ID, postID, isPrivileged, body, parentID); err != nil {
		if errors.Is(err, validator.ErrCommentDepthExceeded) {
			return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Reply depth limit reached")}
		}
		if errors.Is(err, models.ErrParentCommentNotFound) {
			return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Parent comment not found")}
		}
		if errors.Is(err, models.ErrForeignKeyConstraint) {
			return web.StatusError{Code: http.StatusNotFound, Err: models.ErrPostNotFound}
		}
		return err
	}

	// Create notification for the post author
	post, err := h.PostsRepo.GetPost(r.Context(), postID, 0)
	if err == nil && post.UserID > 0 {
		h.NotificationService.Notify(r.Context(), post.UserID, identity.ID, identity.Username, models.TargetPost, postID, models.NotificationTypeComment)
	}

	web.JSONResponse(w, http.StatusOK, map[string]string{"status": "ok"})
	return nil
}

//--------------------------------------------------------------------------------------|

// Delete handles the deletion of a comment.
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) error {
	identity := models.GetIdentity(r.Context())
	commentID := web.FormInt(r, "comment_id", 0)
	if commentID == 0 {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid comment ID")}
	}

	comment, err := h.Repo.GetComment(r.Context(), commentID)
	if err != nil {
		return err
	}

	if !auth.CanManageContent(identity, comment.UserID) {
		log.Printf("[security] user %d (role %s) attempted to delete comment %d (author %d) without permission", identity.ID, identity.Role, commentID, comment.UserID)
		return web.StatusError{Code: http.StatusForbidden, Err: errors.New("Forbidden")}
	}

	_, err = h.Repo.DeleteComment(r.Context(), commentID)
	if err != nil {
		return err
	}

	web.JSONResponse(w, http.StatusOK, map[string]string{"status": "ok"})
	return nil
}
