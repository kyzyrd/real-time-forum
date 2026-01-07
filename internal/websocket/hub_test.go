package websocket

import (
	"context"
	"encoding/json"
	"forum/internal/models"
	"forum/internal/testutil"
	"testing"
	"time"
)

//--------------------------------------------------------------------------------------|

func TestHub_Run(t *testing.T) {
	hub := NewHub(&testutil.MockChatRepo{}, &testutil.MockNotificationsRepo{}, nil)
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
	mockUserRepo := &testutil.MockUserRepo{
		GetByIDFunc: func(ctx context.Context, id int) (*models.User, error) {
			return &models.User{ID: id, Username: "testuser123"}, nil
		},
	}
	hub := NewHub(&testutil.MockChatRepo{}, &testutil.MockNotificationsRepo{}, mockUserRepo)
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

//--------------------------------------------------------------------------------------|

func TestHub_ErrorPaths(t *testing.T) {
	mockChat := &testutil.MockChatRepo{}
	hub := NewHub(mockChat, &testutil.MockNotificationsRepo{}, nil)
	go hub.Run(context.Background())

	t.Run("Invalid Inbound JSON", func(t *testing.T) {
		hub.broadcast <- []byte("invalid json")
		// Should just log and not panic
		time.Sleep(10 * time.Millisecond)
	})

	t.Run("Invalid Private Message Data", func(t *testing.T) {
		wsMsg := wsMessage{
			Type:   "private_message",
			Sender: 1,
			Data:   []byte("invalid data json"),
		}
		raw, _ := json.Marshal(wsMsg)
		hub.broadcast <- raw
		time.Sleep(10 * time.Millisecond)
	})

	t.Run("SaveMessage Error", func(t *testing.T) {
		mockChat.SaveMessageFunc = func(ctx context.Context, senderID, receiverID int, body string) (*models.Message, error) {
			return nil, context.DeadlineExceeded
		}
		msgData := map[string]interface{}{"receiver_id": 2, "body": "fail"}
		raw, _ := json.Marshal(msgData)
		wsMsg := wsMessage{Type: "private_message", Sender: 1, Data: raw}
		wsRaw, _ := json.Marshal(wsMsg)
		hub.broadcast <- wsRaw
		time.Sleep(10 * time.Millisecond)
	})

	t.Run("JSON Marshal Error", func(t *testing.T) {
		// Passing a channel will cause json.Marshal to fail
		hub.broadcastJSON(make(chan int))
		hub.SendToUserJSON(1, make(chan int))
		time.Sleep(10 * time.Millisecond)
	})
}

//--------------------------------------------------------------------------------------|

func TestHub_Shutdown(t *testing.T) {
	hub := NewHub(&testutil.MockChatRepo{}, &testutil.MockNotificationsRepo{}, nil)
	ctx, cancel := context.WithCancel(context.Background())

	client := &Client{UserID: 1, send: make(chan []byte, 1)}
	hub.clients[1] = client

	go hub.Run(ctx)
	cancel()

	// Wait for loop to exit
	time.Sleep(50 * time.Millisecond)

	hub.mu.Lock()
	defer hub.mu.Unlock()
	if len(hub.clients) != 0 {
		t.Error("Clients should have been cleared on shutdown")
	}
}
