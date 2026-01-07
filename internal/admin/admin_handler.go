// Package admin provides administrative functionality for managing
// the forum including content moderation, user role management,
// and handling moderator requests.
package admin

import (
	"context"
	"errors"
	"forum/internal/audit"
	"forum/internal/comments"
	"forum/internal/models"
	"forum/internal/posts"
	"forum/internal/web"
	"log"
	"net/http"
)

//--------------------------------------------------------------------------------------|

type Handler struct {
	Repo         Repository
	PostsRepo    posts.Repository
	CommentsRepo comments.Repository
	Audit        *audit.Service
}

//--------------------------------------------------------------------------------------|

func (h *Handler) Dashboard(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {

	var requests []models.ModeratorRequest
	var err error

	if identity.Role == models.RoleAdmin {
		requests, err = h.Repo.GetPendingModRequests(r.Context())
		if err != nil {
			return err
		}
	}

	reports, err := h.Repo.GetPendingReports(r.Context())
	if err != nil {
		return err
	}

	pendingPosts, err := h.PostsRepo.GetPendingPosts(r.Context())
	if err != nil {
		return err
	}

	pendingComments, err := h.CommentsRepo.GetPendingComments(r.Context())
	if err != nil {
		return err
	}

	web.JSONResponse(w, http.StatusOK, map[string]any{
		"requests":         requests,
		"reports":          reports,
		"pending_posts":    pendingPosts,
		"pending_comments": pendingComments,
		"UserID":           identity.ID,
		"UserRole":         identity.Role,
	})
	return nil
}

//--------------------------------------------------------------------------------------|

func (h *Handler) PromoteUser(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {
	targetUserID := web.FormInt(r, "user_id", 0)
	if targetUserID == 0 {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid user ID")}
	}

	err := h.Repo.UpdateUserRole(r.Context(), targetUserID, models.RoleModerator)
	if err != nil {
		return err
	}

	if err := h.Repo.ResolveModRequest(r.Context(), targetUserID, models.StatusApproved); err != nil {
		log.Printf("[warning] failed to resolve mod request for user %d: %v", targetUserID, err)
	}

	h.Audit.Log(r.Context(), r, identity.ID, "promote_user", "user", targetUserID, "User promoted to moderator")

	web.JSONResponse(w, http.StatusOK, map[string]string{"status": "ok"})
	return nil
}

func (h *Handler) ApprovePost(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {
	return h.handleContentStatus(w, r, identity, "post_id", h.PostsRepo.ApprovePost)
}

func (h *Handler) RejectPost(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {
	return h.handleContentStatus(w, r, identity, "post_id", h.PostsRepo.RejectPost)
}

func (h *Handler) ApproveComment(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {
	return h.handleContentStatus(w, r, identity, "comment_id", h.CommentsRepo.ApproveComment)
}

func (h *Handler) RejectComment(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {
	return h.handleContentStatus(w, r, identity, "comment_id", h.CommentsRepo.RejectComment)
}

//--------------------------------------------------------------------------------------|

func (h *Handler) ResolveReport(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {
	reportID := web.FormInt(r, "report_id", 0)
	action := r.FormValue("action") // "accept" or "dismiss"

	if reportID == 0 {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid report ID")}
	}

	status := models.ReportStatusDismissed
	if action == "accept" {
		status = models.ReportStatusResolved

		// If accepted, we should also reject the reported content
		targetType := r.FormValue("target_type")
		targetID := web.FormInt(r, "target_id", 0)
		if targetID == 0 {
			return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid target ID")}
		}

		if targetType == models.TargetPost {
			if err := h.PostsRepo.RejectPost(r.Context(), targetID); err != nil {
				log.Printf("[error] failed to reject post %d after report acceptance: %v", targetID, err)
			}
		} else if targetType == models.TargetComment {
			if err := h.CommentsRepo.RejectComment(r.Context(), targetID); err != nil {
				log.Printf("[error] failed to reject comment %d after report acceptance: %v", targetID, err)
			}
		}
	}

	if err := h.Repo.ResolveReport(r.Context(), reportID, status); err != nil {
		return err
	}

	h.Audit.Log(r.Context(), r, identity.ID, "resolve_report", "report", reportID, "Report resolved with status: "+status)

	web.JSONResponse(w, http.StatusOK, map[string]string{"status": "ok"})
	return nil
}

//--------------------------------------------------------------------------------------|

func (h *Handler) handleContentStatus(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity, idParam string, action func(context.Context, int) error) error {
	id := web.FormInt(r, idParam, 0)
	if id == 0 {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid ID")}
	}
	if err := action(r.Context(), id); err != nil {
		return err
	}

	targetType := "post"
	if idParam == "comment_id" {
		targetType = "comment"
	}
	h.Audit.Log(r.Context(), r, identity.ID, "moderate_content", targetType, id, "Moderator action on content")

	web.JSONResponse(w, http.StatusOK, map[string]string{"status": "ok"})
	return nil
}
