package websocket

import (
	"context"
	"encoding/json"
	"forum/internal/models"
	"net/http"
	"net/http/httptest"
	"testing"
)

//--------------------------------------------------------------------------------------|

// MockUserRepo implements UserRepository for testing
type MockUserRepo struct {
	getByIDFunc func(ctx context.Context, id int) (*models.User, error)
}

//--------------------------------------------------------------------------------------|

func (m *MockUserRepo) GetByID(ctx context.Context, id int) (*models.User, error) {
	if m.getByIDFunc != nil {
		return m.getByIDFunc(ctx, id)
	}
	return &models.User{ID: id, Username: "testuser"}, nil
}

//--------------------------------------------------------------------------------------|

func TestChatHandler_GetOnlineUsers(t *testing.T) {
	mockUserRepo := &MockUserRepo{
		getByIDFunc: func(ctx context.Context, id int) (*models.User, error) {
			return &models.User{ID: id, Username: "user" + string(rune('0'+id))}, nil
		},
	}
	hub := NewHub(&MockChatRepo{}, &MockNotificationRepo{}, mockUserRepo)
	handler := &ChatHandler{Hub: hub, UserRepo: mockUserRepo}

	hub.clients[1] = &Client{UserID: 1}
	hub.clients[2] = &Client{UserID: 2}

	req := httptest.NewRequest("GET", "/api/online-users", nil)
	w := httptest.NewRecorder()

	if err := handler.GetOnlineUsers(w, req, &models.UserIdentity{ID: 1}); err != nil {
		t.Fatalf("GetOnlineUsers failed: %v", err)
	}

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var online []struct {
		ID       int    `json:"id"`
		Username string `json:"username"`
	}
	json.NewDecoder(w.Body).Decode(&online)
	if len(online) != 2 {
		t.Errorf("Expected 2 online users, got %d", len(online))
	}
}

//--------------------------------------------------------------------------------------|

func TestChatHandler_GetMessages(t *testing.T) {
	mockRepo := &MockChatRepo{
		getMessagesFunc: func(ctx context.Context, user1ID, user2ID, limit, offset int) ([]models.Message, error) {
			return []models.Message{{ID: 1, Body: "test"}}, nil
		},
	}
	handler := &ChatHandler{Repo: mockRepo}

	t.Run("Valid request", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/api/messages?user_id=2", nil)
		// Set identity in context
		ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: 1})
		req = req.WithContext(ctx)

		w := httptest.NewRecorder()

		if err := handler.GetMessages(w, req, &models.UserIdentity{ID: 1}); err != nil {
			t.Fatalf("GetMessages failed: %v", err)
		}

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var msgs []models.Message
		json.NewDecoder(w.Body).Decode(&msgs)
		if len(msgs) != 1 || msgs[0].Body != "test" {
			t.Errorf("Incorrect messages returned: %+v", msgs)
		}
	})

	t.Run("Invalid user ID", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/api/messages?user_id=abc", nil)
		ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: 1})
		req = req.WithContext(ctx)
		w := httptest.NewRecorder()

		err := handler.GetMessages(w, req, &models.UserIdentity{ID: 1})
		if err == nil {
			t.Fatal("Expected error for invalid user_id, got nil")
		}
	})
}
