// Package comments provides functionality for creating, managing,
// and moderating user comments with support for nested replies
// and depth limitations.
package comments

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"forum/internal/auth"
	"forum/internal/models"
	"forum/internal/notifications"
	"forum/internal/posts"
	"forum/internal/utils"
	"forum/internal/validator"
	"forum/internal/web"
	"forum/internal/websocket"
)

//--------------------------------------------------------------------------------------|

type Handler struct {
	Repo              Repository
	PostsRepo         posts.Repository
	NotificationsRepo notifications.Repository
	Hub               *websocket.Hub
}

//--------------------------------------------------------------------------------------|

// Create handles the creation of a new comment on a post.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) error {
	identity := models.GetIdentity(r.Context())

	var postID int
	var body string
	var parentID *int

	// Handle JSON requests
	if r.Header.Get("Content-Type") == "application/json" {
		var req struct {
			PostID   int    `json:"post_id"`
			Body     string `json:"body"`
			ParentID *int   `json:"parent_id,omitempty"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid JSON data")}
		}
		postID = req.PostID
		body = req.Body
		parentID = req.ParentID
	} else {
		// Handle form data - For backward compatibility or if FE sends form data
		// However, in pure SPA mode, we prefer JSON. But deleteComment sends form data.
		// createComment sends JSON.
		// We can keep this for robustness or error out if we want strict JSON.
		// Given api.js createComment sends JSON, we might not strictly need this branch for Create.
		// But let's keep it safe.
		if err := r.ParseForm(); err != nil {
			return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid form data")}
		}

		var err error
		postID, err = utils.ParseInt(r.FormValue("post_id"))
		if err != nil || postID == 0 {
			return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid post ID")}
		}
		body = r.FormValue("body")

		if parentIDStr := r.FormValue("parent_id"); parentIDStr != "" {
			if p_val, err := utils.ParseInt(parentIDStr); err == nil && p_val != 0 {
				parentID = &p_val
			}
		}
	}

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
		h.NotificationsRepo.CreateNotification(r.Context(), post.UserID, identity.ID, models.TargetPost, postID, models.NotificationTypeComment)

		// Real-time signal
		if h.Hub != nil {
			notif := map[string]interface{}{
				"type": "notification",
				"data": map[string]interface{}{
					"type":           models.NotificationTypeComment,
					"actor_username": identity.Username,
					"target_type":    "post",
					"target_id":      postID,
				},
			}
			b, _ := json.Marshal(notif)
			h.Hub.SendToUser(post.UserID, b)
		}
	}

	web.JSONResponse(w, http.StatusOK, map[string]string{"status": "ok"})
	return nil
}

//--------------------------------------------------------------------------------------|

// Delete handles the deletion of a comment.
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) error {
	identity := models.GetIdentity(r.Context())
	if err := r.ParseForm(); err != nil {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid form data")}
	}

	commentID, err := utils.ParseInt(r.FormValue("comment_id"))
	if err != nil || commentID == 0 {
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

//--------------------------------------------------------------------------------------|
