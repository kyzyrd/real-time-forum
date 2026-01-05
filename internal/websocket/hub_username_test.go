package websocket

import (
	"context"
	"encoding/json"
	"forum/internal/models"
	"testing"
	"time"
)

func TestHub_BroadcastStatusUpdate_WithUsername(t *testing.T) {
	mockUserRepo := &MockUserRepo{
		getByIDFunc: func(ctx context.Context, id int) (*models.User, error) {
			return &models.User{ID: id, Username: "testuser123"}, nil
		},
	}
	hub := NewHub(&MockChatRepo{}, &MockNotificationRepo{}, mockUserRepo)
	go hub.Run(context.Background())

	// Create two clients
	client1 := &Client{UserID: 1, send: make(chan []byte, 10)}
	client2 := &Client{UserID: 2, send: make(chan []byte, 10)}

	hub.register <- client1
	time.Sleep(50 * time.Millisecond)

	// Drain status update for client1's registration
	for len(client1.send) > 0 {
		<-client1.send
	}

	// Register client2 - this should broadcast a status update to client1
	hub.register <- client2
	time.Sleep(50 * time.Millisecond)

	// Client1 should receive a status update about client2
	select {
	case msg := <-client1.send:
		var update struct {
			Type string `json:"type"`
			Data struct {
				UserID   int    `json:"user_id"`
				Username string `json:"username"`
				Online   bool   `json:"online"`
			} `json:"data"`
		}
		if err := json.Unmarshal(msg, &update); err != nil {
			t.Fatalf("Failed to unmarshal status update: %v", err)
		}
		if update.Type != "status_update" {
			t.Errorf("Expected type 'status_update', got '%s'", update.Type)
		}
		if update.Data.UserID != 2 {
			t.Errorf("Expected user_id 2, got %d", update.Data.UserID)
		}
		if update.Data.Username != "testuser123" {
			t.Errorf("Expected username 'testuser123', got '%s'", update.Data.Username)
		}
		if !update.Data.Online {
			t.Error("Expected online to be true")
		}
	case <-time.After(1 * time.Second):
		t.Fatal("Timeout waiting for status update")
	}
}
