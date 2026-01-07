package websocket

import (
	"context"
	"encoding/json"
	"forum/internal/models"
	"testing"
	"time"
)

//--------------------------------------------------------------------------------------|

// MockChatRepo implements ChatRepository for testing
type MockChatRepo struct {
	saveMessageFunc func(ctx context.Context, senderID, receiverID int, body string) (*models.Message, error)
	getMessagesFunc func(ctx context.Context, user1ID, user2ID, limit, offset int) ([]models.Message, error)
}

//--------------------------------------------------------------------------------------|

func (m *MockChatRepo) SaveMessage(ctx context.Context, senderID, receiverID int, body string) (*models.Message, error) {
	if m.saveMessageFunc != nil {
		return m.saveMessageFunc(ctx, senderID, receiverID, body)
	}
	return &models.Message{ID: 1, SenderID: senderID, ReceiverID: receiverID, Body: body, Username: "test"}, nil
}

//--------------------------------------------------------------------------------------|

func (m *MockChatRepo) GetMessages(ctx context.Context, user1ID, user2ID, limit, offset int) ([]models.Message, error) {
	if m.getMessagesFunc != nil {
		return m.getMessagesFunc(ctx, user1ID, user2ID, limit, offset)
	}
	return nil, nil
}

//--------------------------------------------------------------------------------------|

// MockNotificationRepo implements notifications.Repository for testing
type MockNotificationRepo struct{}

func (m *MockNotificationRepo) CreateNotification(ctx context.Context, userID, actorID int, targetType string, targetID int, notificationType string) error {
	return nil
}
func (m *MockNotificationRepo) GetUserNotifications(ctx context.Context, userID, limit, offset int) ([]models.Notification, error) {
	return nil, nil
}
func (m *MockNotificationRepo) GetUnreadCount(ctx context.Context, userID int) (int, error) {
	return 0, nil
}
func (m *MockNotificationRepo) MarkAsRead(ctx context.Context, notificationID, userID int) error {
	return nil
}
func (m *MockNotificationRepo) MarkAllAsRead(ctx context.Context, userID int) error {
	return nil
}

//--------------------------------------------------------------------------------------|

func TestHub_Run(t *testing.T) {
	hub := NewHub(&MockChatRepo{}, &MockNotificationRepo{}, nil)
	go hub.Run(context.Background())

	t.Run("Register", func(t *testing.T) {
		client := &Client{UserID: 1, send: make(chan []byte, 1)}
		hub.register <- client

		// Allow some time for registration
		time.Sleep(50 * time.Millisecond)

		online := hub.GetOnlineUsers()
		if len(online) != 1 || online[0] != 1 {
			t.Errorf("Expected user 1 to be online, got %v", online)
		}
	})

	t.Run("Private Message", func(t *testing.T) {
		sender := &Client{UserID: 1, send: make(chan []byte, 10)}
		receiver := &Client{UserID: 2, send: make(chan []byte, 10)}

		hub.register <- sender
		hub.register <- receiver

		// Wait for registrations to settle and drain status updates
		time.Sleep(100 * time.Millisecond)
		for len(sender.send) > 0 {
			<-sender.send
		}
		for len(receiver.send) > 0 {
			<-receiver.send
		}

		msgData := map[string]interface{}{
			"receiver_id": 2,
			"body":        "hello",
		}
		raw, _ := json.Marshal(msgData)

		wsMsg := wsMessage{
			Type:   "private_message",
			Sender: 1,
			Data:   raw,
		}
		wsRaw, _ := json.Marshal(wsMsg)

		hub.broadcast <- wsRaw

		select {
		case msg := <-receiver.send:
			var wrap struct {
				Type string         `json:"type"`
				Data models.Message `json:"data"`
			}
			if err := json.Unmarshal(msg, &wrap); err != nil {
				t.Fatalf("Failed to unmarshal received message: %v", err)
			}
			if wrap.Type != "private_message" || wrap.Data.Body != "hello" {
				t.Errorf("Incorrect message data: %+v", wrap)
			}
		case <-time.After(1 * time.Second):
			t.Fatal("Timeout waiting for private message")
		}
	})

	t.Run("Unregister", func(t *testing.T) {
		client := &Client{UserID: 1, send: make(chan []byte, 1)}
		hub.register <- client
		time.Sleep(10 * time.Millisecond)

		hub.unregister <- client
		time.Sleep(50 * time.Millisecond)

		online := hub.GetOnlineUsers()
		for _, id := range online {
			if id == 1 {
				t.Error("Expected user 1 to be unregistered")
			}
		}
	})
}

//--------------------------------------------------------------------------------------|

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
