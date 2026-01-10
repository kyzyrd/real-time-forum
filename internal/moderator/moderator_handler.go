// Package moderator provides functionality for handling moderator requests
// and managing moderator-specific features.
package moderator

import (
	"errors"
	"forum/internal/models"
	"forum/internal/web"
	"net/http"
)

//--------------------------------------------------------------------------------------|

// Handler handles HTTP requests related to moderator requests and content reporting.
type Handler struct {
	UseCase UseCase
}

//--------------------------------------------------------------------------------------|

// RequestModerator handles the POST request for a user to request becoming a moderator.
func (h *Handler) RequestModerator(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {
	if r.Method != http.MethodPost {
		return web.StatusError{Code: http.StatusMethodNotAllowed, Err: errors.New("method not allowed")}
	}

	if err := h.UseCase.RequestModerator(r.Context(), identity.ID, r); err != nil {
		return err
	}

	web.JSONResponse(w, http.StatusOK, map[string]string{"status": "ok"})
	return nil
}

//--------------------------------------------------------------------------------------|

// ReportContent handles the POST request to report a post or a comment.
func (h *Handler) ReportContent(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {
	targetType := r.FormValue("target_type")
	targetID := web.FormInt(r, "target_id", 0)
	if targetID == 0 {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid target ID")}
	}
	reason := r.FormValue("reason")
	description := r.FormValue("description")

	// Combine reason and description for the UseCase
	fullReason := reason
	if description != "" {
		fullReason = reason + ": " + description
	}

	if err := h.UseCase.ReportContent(r.Context(), identity.ID, targetType, targetID, fullReason, r); err != nil {
		return err
	}

	web.JSONResponse(w, http.StatusOK, map[string]string{"status": "ok"})
	return nil
}
