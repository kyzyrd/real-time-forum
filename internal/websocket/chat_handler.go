package websocket

import (
	"context"
	"encoding/json"
	"errors"
	"forum/internal/models"
	"forum/internal/web"
	"net/http"
)

//--------------------------------------------------------------------------------------|

type ChatHandler struct {
	Repo     ChatRepository
	Hub      *Hub
	UserRepo UserRepository
}

//--------------------------------------------------------------------------------------|

// UserRepository interface for fetching user information
type UserRepository interface {
	GetByID(ctx context.Context, id int) (*models.User, error)
}

//--------------------------------------------------------------------------------------|

func (h *ChatHandler) GetMessages(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {
	otherUserID := web.QueryInt(r, "user_id", 0)
	if otherUserID == 0 {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid user ID")}
	}

	limit := web.QueryInt(r, "limit", 10)
	offset := web.QueryInt(r, "offset", 0)

	messages, err := h.Repo.GetMessages(r.Context(), identity.ID, otherUserID, limit, offset)
	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(messages)
	return nil
}

//--------------------------------------------------------------------------------------|

func (h *ChatHandler) GetOnlineUsers(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {
	onlineIDs := h.Hub.GetOnlineUsers()

	// Fetch user information for each online user
	type OnlineUser struct {
		ID       int    `json:"id"`
		Username string `json:"username"`
	}

	onlineUsers := make([]OnlineUser, 0, len(onlineIDs))
	for _, userID := range onlineIDs {
		user, err := h.UserRepo.GetByID(r.Context(), userID)
		if err != nil {
			// Skip users that can't be found
			continue
		}
		onlineUsers = append(onlineUsers, OnlineUser{
			ID:       user.ID,
			Username: user.Username,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(onlineUsers)
	return nil
}
