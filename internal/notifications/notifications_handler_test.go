// Package notifications provides user notification functionality
// for likes, dislikes, and comments on user content.
package notifications

import (
	"context"
	"errors"
	"forum/internal/models"
	"forum/internal/testutil"
	"forum/internal/web"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

//--------------------------------------------------------------------------------------|

func TestHandler_List(t *testing.T) {

	mockRepo := &testutil.MockNotificationsRepo{
		GetUserNotificationsFunc: func(ctx context.Context, userID, limit, offset int) ([]models.Notification, error) {
			return []models.Notification{{ID: testutil.TestUserID, UserID: userID}}, nil
		},
		GetUnreadCountFunc: func(ctx context.Context, userID int) (int, error) {
			return 1, nil
		},
	}

	h := &Handler{
		Repo: mockRepo,
	}

	req := httptest.NewRequest("GET", "/notifications", nil)
	req.Header.Set("Accept", "application/json")
	ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: testutil.TestUserID, Role: models.RoleUser})
	req = req.WithContext(ctx)

	w := httptest.NewRecorder()
	wrapped := web.NewAppHandler(h.List)
	wrapped(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("List status = %v, want %v", w.Code, http.StatusOK)
	}
}

//--------------------------------------------------------------------------------------|

func TestHandler_MarkAllRead(t *testing.T) {
	mockRepo := &testutil.MockNotificationsRepo{
		MarkAllAsReadFunc: func(ctx context.Context, userID int) error {
			return nil
		},
	}

	h := &Handler{
		Repo: mockRepo,
	}

	req := httptest.NewRequest("POST", "/notifications/read-all", nil)
	ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: testutil.TestUserID, Role: models.RoleUser})
	req = req.WithContext(ctx)

	w := httptest.NewRecorder()
	wrapped := web.NewAppHandler(web.OnlyMethod(http.MethodPost, h.MarkAllAsRead))
	wrapped(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("MarkAllRead status = %v, want %v", w.Code, http.StatusOK)
	}

	t.Run("Method Not Allowed", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/notifications/read-all", nil)
		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(web.OnlyMethod(http.MethodPost, h.MarkAllAsRead))
		wrapped(w, req)
		if w.Code != http.StatusMethodNotAllowed {
			t.Errorf("MarkAllRead GET status = %v, want %v", w.Code, http.StatusMethodNotAllowed)
		}
	})
}

//--------------------------------------------------------------------------------------|

func TestHandler_MarkAsRead(t *testing.T) {
	mockRepo := &testutil.MockNotificationsRepo{
		MarkAsReadFunc: func(ctx context.Context, notificationID, userID int) error {
			return nil
		},
	}

	h := &Handler{
		Repo: mockRepo,
	}

	form := url.Values{}
	form.Add("notification_id", "1")

	req := httptest.NewRequest("POST", "/notifications/1/read", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: testutil.TestUserID, Role: models.RoleUser})
	req = req.WithContext(ctx)

	w := httptest.NewRecorder()
	wrapped := web.NewAppHandler(web.OnlyMethod(http.MethodPost, h.MarkAsRead))
	wrapped(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("MarkAsRead status = %v, want %v", w.Code, http.StatusOK)
	}
}

//--------------------------------------------------------------------------------------|

func TestHandler_GetUnreadCount(t *testing.T) {
	mockRepo := &testutil.MockNotificationsRepo{
		GetUnreadCountFunc: func(ctx context.Context, userID int) (int, error) {
			return 5, nil
		},
	}

	h := &Handler{
		Repo: mockRepo,
	}

	req := httptest.NewRequest("GET", "/notifications/count", nil)
	count := h.GetUnreadCount(req, 1)

	if count != 5 {
		t.Errorf("GetUnreadCount() = %d, want 5", count)
	}

	t.Run("Guest User", func(t *testing.T) {
		count := h.GetUnreadCount(req, 0)
		if count != 0 {
			t.Errorf("GetUnreadCount(guest) = %d, want 0", count)
		}
	})

	t.Run("Database Error", func(t *testing.T) {
		mockRepo.GetUnreadCountFunc = func(ctx context.Context, userID int) (int, error) {
			return 0, errors.New("db error")
		}
		count := h.GetUnreadCount(req, 1)
		if count != 0 {
			t.Errorf("GetUnreadCount(error) = %d, want 0", count)
		}
	})
}

//--------------------------------------------------------------------------------------|

func TestHandler_MarkAsRead_Errors(t *testing.T) {

	h := &Handler{Repo: &testutil.MockNotificationsRepo{}}

	t.Run("Invalid ID", func(t *testing.T) {
		form := url.Values{}
		form.Add("notification_id", "abc")
		req := httptest.NewRequest("POST", "/read", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(web.OnlyMethod(http.MethodPost, h.MarkAsRead))
		wrapped(w, req)
		if w.Code != http.StatusBadRequest {
			t.Errorf("MarkAsRead(invalid ID) status = %v, want %v", w.Code, http.StatusBadRequest)
		}
	})

	t.Run("Method Not Allowed", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/read", nil)
		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(web.OnlyMethod(http.MethodPost, h.MarkAsRead))
		wrapped(w, req)
		if w.Code != http.StatusMethodNotAllowed {
			t.Errorf("MarkAsRead GET status = %v, want %v", w.Code, http.StatusMethodNotAllowed)
		}
	})
}

//--------------------------------------------------------------------------------------|

func TestHandler_GetUnreadCountHandler(t *testing.T) {
	mockRepo := &testutil.MockNotificationsRepo{
		GetUnreadCountFunc: func(ctx context.Context, userID int) (int, error) {
			return 3, nil
		},
	}

	h := &Handler{Repo: mockRepo}

	req := httptest.NewRequest("GET", "/notifications/unread-count", nil)
	ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: testutil.TestUserID, Role: models.RoleUser})
	req = req.WithContext(ctx)

	w := httptest.NewRecorder()
	wrapped := web.NewAppHandler(h.GetUnreadCountHandler)
	wrapped(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("GetUnreadCountHandler status = %v, want %v", w.Code, http.StatusOK)
	}
	if !strings.Contains(w.Body.String(), `"count":3`) {
		t.Errorf("GetUnreadCountHandler body = %v, want count:3", w.Body.String())
	}
}
