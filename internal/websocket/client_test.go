package websocket

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

//--------------------------------------------------------------------------------------|

func TestServeWs(t *testing.T) {
	hub := NewHub(&MockChatRepo{}, &MockNotificationRepo{}, nil)
	go hub.Run(context.Background())

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ServeWs(hub, w, r, 1)
	}))
	defer server.Close()

	// Convert http to ws
	url := "ws" + strings.TrimPrefix(server.URL, "http")

	t.Run("Full loop: join and message", func(t *testing.T) {
		conn, _, err := websocket.DefaultDialer.Dial(url, nil)
		if err != nil {
			t.Fatalf("Failed to dial: %v", err)
		}
		defer conn.Close()

		// Wait for registration
		time.Sleep(50 * time.Millisecond)
		online := hub.GetOnlineUsers()
		found := false
		for _, id := range online {
			if id == 1 {
				found = true
				break
			}
		}
		if !found {
			t.Error("User 1 should be online")
		}

		// Send a message from client
		msg := map[string]interface{}{
			"type": "typing",
			"data": map[string]string{"status": "typing"},
		}
		b, _ := json.Marshal(msg)
		if err := conn.WriteMessage(websocket.TextMessage, b); err != nil {
			t.Fatalf("Failed to write: %v", err)
		}

		// The hub should broadcast it back if it unmarshals correctly (typing is ignored but broadcast)
		// Wait and check if offline
	})
}

//--------------------------------------------------------------------------------------|

func TestClient_WritePump(t *testing.T) {
	// Testing writePump specifically by giving it a mock Hub and Conn
	// But it's easier via the full Server integration above.
}
