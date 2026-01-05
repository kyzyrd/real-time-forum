package websocket

import (
	"context"
	"encoding/json"
	"forum/internal/notifications"
	"log"
	"sync"
	"time"
)

const (
	dbTimeout = 5 * time.Second
)

// Hub maintains the set of active clients and broadcasts messages to the clients.
type Hub struct {
	// Registered clients by UserID.
	clients map[int]*Client

	// Inbound messages from the clients.
	broadcast chan []byte

	// Register requests from the clients.
	register chan *Client

	// Unregister requests from clients.
	unregister chan *Client

	mu sync.RWMutex

	ChatRepo          ChatRepository
	NotificationsRepo notifications.Repository
	UserRepo          UserRepository
}

func NewHub(chatRepo ChatRepository, notificationsRepo notifications.Repository, userRepo UserRepository) *Hub {
	return &Hub{
		broadcast:         make(chan []byte),
		register:          make(chan *Client),
		unregister:        make(chan *Client),
		clients:           make(map[int]*Client),
		ChatRepo:          chatRepo,
		NotificationsRepo: notificationsRepo,
		UserRepo:          userRepo,
	}
}

type wsMessage struct {
	Type   string          `json:"type"`
	Sender int             `json:"sender,omitempty"`
	Data   json.RawMessage `json:"data"`
}

func (h *Hub) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			h.mu.Lock()
			for _, client := range h.clients {
				close(client.send)
				delete(h.clients, client.UserID)
			}
			h.mu.Unlock()
			return
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client.UserID] = client
			h.mu.Unlock()
			h.broadcastStatusUpdate(client.UserID, true)

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client.UserID]; ok {
				delete(h.clients, client.UserID)
				close(client.send)
				h.mu.Unlock()
				h.broadcastStatusUpdate(client.UserID, false)
			} else {
				h.mu.Unlock()
			}

		case message := <-h.broadcast:
			h.handleInbound(message)
		}
	}
}

func (h *Hub) handleInbound(message []byte) {
	var wsMsg wsMessage
	if err := json.Unmarshal(message, &wsMsg); err != nil {
		log.Printf("WebSocket unmarshal error: %v", err)
		return
	}

	switch wsMsg.Type {
	case "private_message":
		h.handlePrivateMessage(wsMsg)
	default:
		// Broadcast other types (like typing) if needed, otherwise ignore.
	}
}

func (h *Hub) handlePrivateMessage(wsMsg wsMessage) {
	var data struct {
		ReceiverID int    `json:"receiver_id"`
		Body       string `json:"body"`
	}
	if err := json.Unmarshal(wsMsg.Data, &data); err != nil {
		log.Printf("HandlePrivateMessage unmarshal error: %v", err)
		return
	}

	// Persist to database
	ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
	defer cancel()

	msg, err := h.ChatRepo.SaveMessage(ctx, wsMsg.Sender, data.ReceiverID, data.Body)
	if err != nil {
		log.Printf("Failed to save message: %v", err)
		return
	}

	// Prepare payload for delivery
	payload := map[string]interface{}{
		"type": "private_message",
		"data": msg,
	}
	b, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Failed to marshal message payload: %v", err)
		return
	}

	// Send to receiver
	h.SendToUser(data.ReceiverID, b)

	// Send echo to sender
	h.SendToUser(wsMsg.Sender, b)
}

func (h *Hub) broadcastStatusUpdate(userID int, online bool) {
	// Fetch username for the user
	username := ""
	if h.UserRepo != nil {
		ctx, cancel := context.WithTimeout(context.Background(), dbTimeout)
		defer cancel()
		user, err := h.UserRepo.GetByID(ctx, userID)
		if err == nil && user != nil {
			username = user.Username
		}
	}

	update := map[string]interface{}{
		"type": "status_update",
		"data": map[string]interface{}{
			"user_id":  userID,
			"username": username,
			"online":   online,
		},
	}
	b, _ := json.Marshal(update)
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, client := range h.clients {
		select {
		case client.send <- b:
		default:
			// Client's buffer is full, they are likely a slow client or disconnected.
		}
	}
}

func (h *Hub) SendToUser(userID int, message []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if client, ok := h.clients[userID]; ok {
		select {
		case client.send <- message:
		default:
			// Non-blocking send
		}
	}
}

func (h *Hub) GetOnlineUsers() []int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	online := make([]int, 0, len(h.clients))
	for userID := range h.clients {
		online = append(online, userID)
	}
	return online
}
