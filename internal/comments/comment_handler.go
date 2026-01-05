// Package comments provides functionality for creating, managing,
// and moderating user comments with support for nested replies
// and depth limitations.
package comments

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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
	Templates         *web.TemplateStore
	Hub               *websocket.Hub
}

//--------------------------------------------------------------------------------------|

// Create handles the creation of a new comment on a post.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) error {
	identity := models.GetIdentity(r.Context())
	if err := r.ParseForm(); err != nil {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid form data")}
	}

	postID, err := utils.ParseInt(r.FormValue("post_id"))
	if err != nil || postID == 0 {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid post ID")}
	}
	body := r.FormValue("body")

	if err := validator.ValidateCommentBody(body); err != nil {
		h.renderPostWithCommentError(w, r, identity, postID, body, err.Error())
		return nil
	}

	var parentID *int
	if parentIDStr := r.FormValue("parent_id"); parentIDStr != "" {
		if p_val, err := utils.ParseInt(parentIDStr); err == nil && p_val != 0 {
			parentID = &p_val
		}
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

	if r.Header.Get("Accept") == "application/json" || r.Header.Get("Content-Type") == "application/json" {
		web.JSONResponse(w, http.StatusOK, map[string]string{"status": "ok"})
		return nil
	}

	http.Redirect(w, r, fmt.Sprintf("/posts/%d", postID), http.StatusSeeOther)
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

	postID, err := h.Repo.DeleteComment(r.Context(), commentID)
	if err != nil {
		return err
	}

	if r.Header.Get("Content-Type") == "application/json" || r.Header.Get("Accept") == "application/json" {
		web.JSONResponse(w, http.StatusOK, map[string]string{"status": "ok"})
		return nil
	}

	http.Redirect(w, r, fmt.Sprintf("/posts/%d", postID), http.StatusSeeOther)
	return nil
}

//--------------------------------------------------------------------------------------|

func (h *Handler) renderPostWithCommentError(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity, postID int, body, errorMsg string) {
	ctx := context.Background()
	post, err := h.PostsRepo.GetPost(ctx, postID, identity.ID)
	if err != nil {
		log.Printf("Template error: failed to get post: %v", err)
		return
	}

	commentsList, err := h.PostsRepo.GetPostComments(ctx, postID, identity.ID, identity.Role)
	if err != nil {
		log.Printf("Template error: failed to get comments: %v", err)
		return
	}

	organized := models.OrganizeComments(commentsList, models.MaxCommentDepth)
	web.Respond(w, r, h.Templates, web.TemplatePost, http.StatusOK, web.LayoutData{
		UserID:   identity.ID,
		UserRole: identity.Role,
		Data: map[string]any{
			"Post":     post,
			"Comments": organized,
			"Error":    errorMsg,
			"Body":     body,
		},
	})
}
