// Package admin provides administrative functionality for managing
// the forum including content moderation, user role management,
// and handling moderator requests.
package admin

import (
	"context"
	"errors"
	"forum/internal/models"
	"forum/internal/web"
	"net/http"
)

//--------------------------------------------------------------------------------------|

type Handler struct {
	UseCase UseCase
}

//--------------------------------------------------------------------------------------|

func (h *Handler) Dashboard(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {
	data, err := h.UseCase.GetDashboard(r.Context(), identity.Role)
	if err != nil {
		return err
	}

	data["UserID"] = identity.ID
	data["UserRole"] = identity.Role

	web.JSONResponse(w, http.StatusOK, data)
	return nil
}

//--------------------------------------------------------------------------------------|

func (h *Handler) PromoteUser(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {
	targetUserID := web.FormInt(r, "user_id", 0)
	if targetUserID == 0 {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid user ID")}
	}

	if err := h.UseCase.PromoteUser(r.Context(), targetUserID, identity.ID, r); err != nil {
		return err
	}

	web.JSONResponse(w, http.StatusOK, map[string]string{"status": "ok"})
	return nil
}

func (h *Handler) ApprovePost(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {
	id := web.FormInt(r, "post_id", 0)
	if id == 0 {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid ID")}
	}
	return h.handleContentAction(w, r, identity, id, h.UseCase.ApprovePost)
}

func (h *Handler) RejectPost(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {
	id := web.FormInt(r, "post_id", 0)
	if id == 0 {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid ID")}
	}
	return h.handleContentAction(w, r, identity, id, h.UseCase.RejectPost)
}

func (h *Handler) ApproveComment(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {
	id := web.FormInt(r, "comment_id", 0)
	if id == 0 {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid ID")}
	}
	return h.handleContentAction(w, r, identity, id, h.UseCase.ApproveComment)
}

func (h *Handler) RejectComment(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {
	id := web.FormInt(r, "comment_id", 0)
	if id == 0 {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid ID")}
	}
	return h.handleContentAction(w, r, identity, id, h.UseCase.RejectComment)
}

//--------------------------------------------------------------------------------------|

func (h *Handler) ResolveReport(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {
	reportID := web.FormInt(r, "report_id", 0)
	action := r.FormValue("action") // "accept" or "dismiss"

	if reportID == 0 {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid report ID")}
	}

	targetType := r.FormValue("target_type")
	targetID := web.FormInt(r, "target_id", 0)
	if action == "accept" && targetID == 0 {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid target ID")}
	}

	if err := h.UseCase.ResolveReport(r.Context(), reportID, action, targetType, targetID, identity.ID, r); err != nil {
		return err
	}

	web.JSONResponse(w, http.StatusOK, map[string]string{"status": "ok"})
	return nil
}

//--------------------------------------------------------------------------------------|

func (h *Handler) handleContentAction(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity, id int, action func(context.Context, int, int, *http.Request) error) error {
	if err := action(r.Context(), id, identity.ID, r); err != nil {
		return err
	}
	web.JSONResponse(w, http.StatusOK, map[string]string{"status": "ok"})
	return nil
}
