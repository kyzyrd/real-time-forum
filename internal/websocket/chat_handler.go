package websocket

import (
	"encoding/json"
	"errors"
	"forum/internal/models"
	"forum/internal/utils"
	"forum/internal/web"
	"net/http"
)

type ChatHandler struct {
	Repo ChatRepository
	Hub  *Hub
}

func (h *ChatHandler) GetMessages(w http.ResponseWriter, r *http.Request) error {
	identity := models.GetIdentity(r.Context())
	otherUserID, err := utils.ParseInt(r.URL.Query().Get("user_id"))
	if err != nil || otherUserID == 0 {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid user ID")}
	}

	limit, _ := utils.ParseInt(r.URL.Query().Get("limit"))
	if limit == 0 {
		limit = 10
	}
	offset, _ := utils.ParseInt(r.URL.Query().Get("offset"))

	messages, err := h.Repo.GetMessages(r.Context(), identity.ID, otherUserID, limit, offset)
	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(messages)
	return nil
}

func (h *ChatHandler) GetOnlineUsers(w http.ResponseWriter, r *http.Request) error {
	onlineIDs := h.Hub.GetOnlineUsers()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(onlineIDs)
	return nil
}
