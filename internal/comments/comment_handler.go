// Package comments provides functionality for creating, managing,
// and moderating user comments with support for nested replies
// and depth limitations.
package comments

import (
	"errors"
	"net/http"

	"forum/internal/models"
	"forum/internal/validator"
	"forum/internal/web"
)

// Handler handles comment-related HTTP requests.
type Handler struct {
	UseCase UseCase
}

//--------------------------------------------------------------------------------------|

// Create handles the creation of a new comment on a post.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {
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

	c := &models.Comment{
		Body: body,
	}

	if err := validator.ValidateComment(c); err != nil {
		return err
	}

	if err := h.UseCase.CreateComment(r.Context(), identity.ID, postID, identity.Role, body, parentID, r); err != nil {
		return err
	}

	web.JSONResponse(w, http.StatusOK, map[string]string{"status": "ok"})
	return nil
}

//--------------------------------------------------------------------------------------|

// Delete handles the deletion of a comment.
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {
	commentID := web.FormInt(r, "comment_id", 0)
	if commentID == 0 {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid comment ID")}
	}

	if err := h.UseCase.DeleteComment(r.Context(), commentID, identity.ID, identity.Role, identity.Username, r); err != nil {
		if err.Error() == "forbidden" {
			return web.StatusError{Code: http.StatusForbidden, Err: errors.New("Forbidden")}
		}
		return err
	}

	web.JSONResponse(w, http.StatusOK, map[string]string{"status": "ok"})
	return nil
}
