// Package notifications provides user notification functionality
// for likes, dislikes, and comments on user content.
package notifications

import (
	"errors"
	"forum/internal/models"
	"forum/internal/utils"
	"forum/internal/web"
	"log"
	"net/http"
)

//--------------------------------------------------------------------------------------|

type Handler struct {
	Repo Repository
}

//--------------------------------------------------------------------------------------|

func (h *Handler) List(w http.ResponseWriter, r *http.Request) error {
	identity := models.GetIdentity(r.Context())

	limit, offset := web.GetLimitOffset(r)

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

func (h *Handler) GetUnreadCountHandler(w http.ResponseWriter, r *http.Request) error {
	identity := models.GetIdentity(r.Context())
	count, err := h.Repo.GetUnreadCount(r.Context(), identity.ID)
	if err != nil {
		return err
	}

	web.JSONResponse(w, http.StatusOK, map[string]int{"count": count})
	return nil
}

//--------------------------------------------------------------------------------------|

func (h *Handler) MarkAsRead(w http.ResponseWriter, r *http.Request) error {
	identity := models.GetIdentity(r.Context())

	notificationID, err := utils.ParseInt(r.FormValue("notification_id"))
	if err != nil || notificationID == 0 {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid notification ID")}
	}

	if err := h.Repo.MarkAsRead(r.Context(), notificationID, identity.ID); err != nil {
		return err
	}

	web.JSONResponse(w, http.StatusOK, map[string]string{"status": "ok"})
	return nil
}

//--------------------------------------------------------------------------------------|

func (h *Handler) MarkAllAsRead(w http.ResponseWriter, r *http.Request) error {
	identity := models.GetIdentity(r.Context())
	log.Printf("MarkAllAsRead called for user %d", identity.ID)

	if err := h.Repo.MarkAllAsRead(r.Context(), identity.ID); err != nil {
		log.Printf("MarkAllAsRead error: %v", err)
		return err
	}

	log.Printf("MarkAllAsRead success for user %d", identity.ID)

	web.JSONResponse(w, http.StatusOK, map[string]string{"status": "ok"})
	return nil
}

//--------------------------------------------------------------------------------------|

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

//--------------------------------------------------------------------------------------|
