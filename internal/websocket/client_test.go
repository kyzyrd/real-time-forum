package websocket

import (
	"context"
	"encoding/json"
	"forum/internal/testutil"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

//--------------------------------------------------------------------------------------|

func TestServeWs(t *testing.T) {
	hub := NewHub(&testutil.MockChatRepo{}, &testutil.MockNotificationsRepo{}, nil)
	go hub.Run(context.Background())

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ServeWs(hub, w, r, 1)
	}))
	defer server.Close()

	url := "ws" + strings.TrimPrefix(server.URL, "http")

	t.Run("Full loop: join and message", func(t *testing.T) {
		conn, _, err := websocket.DefaultDialer.Dial(url, nil)
		if err != nil {
			t.Fatalf("Failed to dial: %v", err)
		}
		defer conn.Close()

		// Wait for registration with a timeout-aware check
		deadline := time.Now().Add(1 * time.Second)
		registered := false
		for time.Now().Before(deadline) {
			online := hub.GetOnlineUsers()
			for _, id := range online {
				if id == 1 {
					registered = true
					break
				}
			}
			if registered {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}

		if !registered {
			t.Fatal("User 1 failed to register in time")
		}

		// Send a message from client
		msg := map[string]interface{}{
			"type": "typing",
			"data": map[string]string{"status": "active"},
		}
		b, _ := json.Marshal(msg)
		if err := conn.WriteMessage(websocket.TextMessage, b); err != nil {
			t.Fatalf("Failed to write: %v", err)
		}

		// We might receive the status update message first.
		// We loop until we find the typing message.
		deadline = time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			_, p, err := conn.ReadMessage()
			if err != nil {
				t.Fatalf("Failed to read: %v", err)
			}

			var received struct {
				Type   string `json:"type"`
				Sender int    `json:"sender"`
			}
			if err := json.Unmarshal(p, &received); err != nil {
				t.Fatalf("Failed to unmarshal: %v", err)
			}

			if received.Type == "typing" {
				if received.Sender != 1 {
					t.Errorf("Expected sender 1, got %d", received.Sender)
				}
				return // Success
			}
			// Otherwise it's probably a status_update, keep waiting
		}
		t.Fatal("Timed out waiting for typing message")
	})
}
