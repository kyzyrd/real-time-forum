// Package notifications provides user notification functionality
// for likes, dislikes, and comments on user content.
package notifications

import (
	"errors"
	"forum/internal/models"
	"forum/internal/web"
	"net/http"
)

//--------------------------------------------------------------------------------------|

// Handler handles HTTP requests for user notifications.
type Handler struct {
	Repo Repository
}

//--------------------------------------------------------------------------------------|

// List handles the request to retrieve a paginated list of notifications for the authenticated user.
func (h *Handler) List(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {
	limit := web.QueryInt(r, "limit", web.DefaultLimit)
	if limit > web.MaxLimit {
		limit = web.MaxLimit
	}
	offset := web.QueryInt(r, "offset", 0)
	if offset < 0 {
		offset = 0
	}

	notifications, err := h.Repo.GetUserNotifications(r.Context(), identity.ID, limit, offset)
	if err != nil {
		return err
	}

	web.JSONResponse(w, http.StatusOK, map[string]any{
		"notifications": notifications,
		"UserID":        identity.ID,
		"UserRole":      identity.Role,
	})
	return nil
}

//--------------------------------------------------------------------------------------|

// GetUnreadCountHandler handles the API request to get the number of unread notifications.
func (h *Handler) GetUnreadCountHandler(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {
	count, err := h.Repo.GetUnreadCount(r.Context(), identity.ID)
	if err != nil {
		return err
	}

	web.JSONResponse(w, http.StatusOK, map[string]int{"count": count})
	return nil
}

//--------------------------------------------------------------------------------------|

// MarkAsRead handles the request to mark a specific notification as read.
func (h *Handler) MarkAsRead(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {
	notificationID := web.FormInt(r, "notification_id", 0)
	if notificationID == 0 {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid notification ID")}
	}

	if err := h.Repo.MarkAsRead(r.Context(), notificationID, identity.ID); err != nil {
		return err
	}

	web.JSONResponse(w, http.StatusOK, map[string]string{"status": "ok"})
	return nil
}

//--------------------------------------------------------------------------------------|

// MarkAllAsRead handles the request to mark all notifications for the authenticated user as read.
func (h *Handler) MarkAllAsRead(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {
	if err := h.Repo.MarkAllAsRead(r.Context(), identity.ID); err != nil {
		return err
	}

	web.JSONResponse(w, http.StatusOK, map[string]string{"status": "ok"})
	return nil
}

//--------------------------------------------------------------------------------------|

// GetUnreadCount returns the unread notification count for a specific user ID.
func (h *Handler) GetUnreadCount(r *http.Request, userID int) int {
	if userID == 0 {
		return 0
	}

	count, err := h.Repo.GetUnreadCount(r.Context(), userID)
	if err != nil {
		return 0
	}
	return count
}
