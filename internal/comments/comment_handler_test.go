// Package comments provides functionality for creating, managing,
// and moderating user comments with support for nested replies
// and depth limitations.
package comments

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"forum/internal/audit"
	"forum/internal/models"
	"forum/internal/notifications"
	"forum/internal/testutil"
	"forum/internal/web"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

//--------------------------------------------------------------------------------------|

// TestHandler_Create verifies that comments are correctly created, ensuring
// proper validation, privilege checks, and integration with the post service.
func TestHandler_Create(t *testing.T) {

	mockRepo := &testutil.MockCommentsRepo{
		CreateCommentFunc: func(ctx context.Context, userID, postID int, isPrivileged bool, body string, parentID *int) error {
			return nil
		},
	}
	mockPosts := &testutil.MockPostsRepo{
		GetPostFunc: func(ctx context.Context, postID, userID int, role string) (*models.Post, error) {
			return &models.Post{ID: 1, UserID: 1, Approved: true}, nil
		},
	}

	h := &Handler{
		UseCase: NewUseCase(mockRepo, mockPosts, notifications.NewService(&testutil.MockNotificationsRepo{}, nil), audit.NewService(nil)),
	}

	payload := map[string]interface{}{
		"post_id": testutil.TestPostID,
		"body":    "Test comment content",
	}
	jsonBody, _ := json.Marshal(payload)

	req := httptest.NewRequest("POST", "/comments", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: testutil.TestUserID, Role: models.RoleUser})
	req = req.WithContext(ctx)

	wrapped := web.NewAppHandler(web.OnlyMethod(http.MethodPost, h.Create))
	wrapped(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Create status = %v, want %v", w.Code, http.StatusOK)
	}

	t.Run("Post Not Found", func(t *testing.T) {
		mockRepo.CreateCommentFunc = func(ctx context.Context, userID, postID int, isPrivileged bool, body string, parentID *int) error {
			return models.ErrForeignKeyConstraint
		}
		payload := map[string]interface{}{
			"post_id": 999,
			"body":    "Test",
		}
		jsonBody, _ := json.Marshal(payload)

		req := httptest.NewRequest("POST", "/comments", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: 1, Role: models.RoleUser})
		req = req.WithContext(ctx)

		wrapped := web.NewAppHandler(web.OnlyMethod(http.MethodPost, h.Create))
		wrapped(w, req)

		if w.Code != http.StatusNotFound {
			t.Errorf("Create post not found status = %v, want %v", w.Code, http.StatusNotFound)
		}
	})

	t.Run("Method Not Allowed", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/comments", nil)
		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(web.OnlyMethod(http.MethodPost, h.Create))
		wrapped(w, req)

		if w.Code != http.StatusMethodNotAllowed {
			t.Errorf("Create GET status = %v, want %v", w.Code, http.StatusMethodNotAllowed)
		}
	})

	t.Run("Validation Error", func(t *testing.T) {
		mockPosts.GetPostFunc = func(ctx context.Context, postID, userID int, role string) (*models.Post, error) {
			return &models.Post{ID: 1, UserID: 1, Approved: true}, nil
		}
		payload := map[string]interface{}{
			"post_id": 1,
			"body":    "",
		}
		jsonBody, _ := json.Marshal(payload)

		req := httptest.NewRequest("POST", "/comments", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: 1, Role: models.RoleUser})
		req = req.WithContext(ctx)

		wrapped := web.NewAppHandler(web.OnlyMethod(http.MethodPost, h.Create))
		wrapped(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("Create validation error status = %v, want %v", w.Code, http.StatusBadRequest)
		}
	})
}

//--------------------------------------------------------------------------------------|

// TestHandler_Delete ensures that the comment deletion endpoint correctly processes
// deletion requests, validating permissions and handling user responses.
func TestHandler_Delete(t *testing.T) {

	mockRepo := &testutil.MockCommentsRepo{
		GetCommentFunc: func(ctx context.Context, id int) (*models.Comment, error) {
			return &models.Comment{ID: 1, UserID: 1}, nil
		},
		DeleteCommentFunc: func(ctx context.Context, id int) (int, error) {
			return 1, nil
		},
	}

	h := &Handler{
		UseCase: NewUseCase(mockRepo, nil, nil, audit.NewService(nil)),
	}

	form := url.Values{}
	form.Add("comment_id", "1") // comment_id still needs to be a string for form

	req := httptest.NewRequest("POST", "/comments/delete", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// Inject identity into context
	ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{
		ID:   1,
		Role: models.RoleUser,
	})
	req = req.WithContext(ctx)

	w := httptest.NewRecorder()

	wrapped := web.NewAppHandler(web.OnlyMethod(http.MethodPost, h.Delete))
	wrapped(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Delete status = %v, want %v", w.Code, http.StatusOK)
	}

	t.Run("Delete Not Found", func(t *testing.T) {
		mockRepo.GetCommentFunc = func(ctx context.Context, id int) (*models.Comment, error) {
			return nil, sql.ErrNoRows
		}
		form := url.Values{}
		form.Add("comment_id", "999")

		req := httptest.NewRequest("POST", "/comments/delete", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: 1})
		req = req.WithContext(ctx)

		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(web.OnlyMethod(http.MethodPost, h.Delete))
		wrapped(w, req)

		if w.Code != http.StatusNotFound {
			t.Errorf("Delete not found status = %v, want %v", w.Code, http.StatusNotFound)
		}
	})

	t.Run("Delete Forbidden", func(t *testing.T) {
		mockRepo.GetCommentFunc = func(ctx context.Context, id int) (*models.Comment, error) {
			return &models.Comment{ID: 1, UserID: 1}, nil
		}
		form := url.Values{}
		form.Add("comment_id", "1")

		req := httptest.NewRequest("POST", "/comments/delete", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		// User 2 trying to delete User 1's comment
		ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{
			ID:   2,
			Role: models.RoleUser,
		})
		req = req.WithContext(ctx)

		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(web.OnlyMethod(http.MethodPost, h.Delete))
		wrapped(w, req)

		if w.Code != http.StatusForbidden {
			t.Errorf("Delete forbidden status = %v, want %v", w.Code, http.StatusForbidden)
		}
	})
}

//--------------------------------------------------------------------------------------|

// TestHandler_Create_JSON performs detailed testing of the JSON payload parsing and validation
// for comment creation, covering success cases, optional fields, and malformed inputs.
func TestHandler_Create_JSON(t *testing.T) {
	mockRepo := &testutil.MockCommentsRepo{
		CreateCommentFunc: func(ctx context.Context, userID, postID int, isPrivileged bool, body string, parentID *int) error {
			return nil
		},
	}
	mockPosts := &testutil.MockPostsRepo{
		GetPostFunc: func(ctx context.Context, postID, userID int, role string) (*models.Post, error) {
			return &models.Post{ID: 1, UserID: 1, Approved: true}, nil
		},
	}
	mockNotifs := &testutil.MockNotificationsRepo{
		CreateNotificationFunc: func(ctx context.Context, userID, actorID int, targetType string, targetID int, notificationType string) error {
			return nil
		},
	}

	handler := &Handler{
		UseCase: NewUseCase(mockRepo, mockPosts, notifications.NewService(mockNotifs, nil), audit.NewService(nil)),
	}

	t.Run("Valid JSON request", func(t *testing.T) {
		payload := map[string]interface{}{
			"post_id": 1,
			"body":    "This is a test comment",
		}
		jsonBody, _ := json.Marshal(payload)

		req := httptest.NewRequest("POST", "/comments/create", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")

		// Add user identity
		ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{
			ID: testutil.TestUserID, Username: testutil.ValidTestUsername, Role: models.RoleUser,
		})
		req = req.WithContext(ctx)

		w := httptest.NewRecorder()

		err := handler.Create(w, req, &models.UserIdentity{ID: 1, Username: "testuser", Role: "user"})
		if err != nil {
			t.Fatalf("Create returned error: %v", err)
		}

		if w.Code != http.StatusOK {
			t.Errorf("Expected status OK, got %d", w.Code)
		}

		var resp map[string]string
		if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
			t.Fatalf("Failed to decode response: %v", err)
		}
		if resp["status"] != "ok" {
			t.Errorf("Expected status 'ok', got %s", resp["status"])
		}
	})

	t.Run("Valid JSON request with parent_id", func(t *testing.T) {
		payload := map[string]interface{}{
			"post_id":   1,
			"parent_id": 2,
			"body":      "This is a reply",
		}
		jsonBody, _ := json.Marshal(payload)

		req := httptest.NewRequest("POST", "/comments/create", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")

		ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{
			ID: 1, Username: "testuser", Role: "user",
		})
		req = req.WithContext(ctx)

		w := httptest.NewRecorder()

		err := handler.Create(w, req, &models.UserIdentity{ID: 1, Username: "testuser", Role: "user"})
		if err != nil {
			t.Fatalf("Create returned error: %v", err)
		}

		if w.Code != http.StatusOK {
			t.Errorf("Expected status OK, got %d", w.Code)
		}
	})

	t.Run("Invalid JSON - missing post_id", func(t *testing.T) {
		payload := map[string]interface{}{
			"body": "Missing post id",
			// post_id omitted (0 value)
		}
		jsonBody, _ := json.Marshal(payload)

		req := httptest.NewRequest("POST", "/comments/create", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")

		ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{
			ID: 1, Username: "testuser", Role: "user",
		})
		req = req.WithContext(ctx)

		w := httptest.NewRecorder()

		err := handler.Create(w, req, &models.UserIdentity{ID: 1, Username: "testuser", Role: "user"})
		if err == nil {
			t.Fatal("Expected error for missing post_id, got nil")
		}
	})

	t.Run("Invalid JSON - empty body", func(t *testing.T) {
		payload := map[string]interface{}{
			"post_id": 1,
			"body":    "",
		}
		jsonBody, _ := json.Marshal(payload)

		req := httptest.NewRequest("POST", "/comments/create", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")

		ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{
			ID: 1, Username: "testuser", Role: "user",
		})
		req = req.WithContext(ctx)

		w := httptest.NewRecorder()

		err := handler.Create(w, req, &models.UserIdentity{ID: 1, Username: "testuser", Role: "user"})

		// Assert that it returns an error
		if err == nil {
			t.Fatal("Expected error for empty body")
		}
	})

	t.Run("Invalid Body - Too Long", func(t *testing.T) {
		longBody := make([]byte, 10000) // Oversized
		payload := map[string]interface{}{
			"post_id": 1,
			"body":    string(longBody),
		}
		jsonBody, _ := json.Marshal(payload)

		req := httptest.NewRequest("POST", "/comments/create", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")

		ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{
			ID: 1, Username: "testuser", Role: "user",
		})
		req = req.WithContext(ctx)
		w := httptest.NewRecorder()

		err := handler.Create(w, req, &models.UserIdentity{ID: 1, Username: "testuser", Role: "user"})
		if err == nil {
			t.Fatal("Expected error for body too long")
		}
		if err != models.ErrInvalidCommentBody {
			// Also checking if it's wrapped or similar, but simplified here
			if err.Error() != models.ErrInvalidCommentBody.Error() {
				t.Errorf("Expected invalid comment body error, got: %v", err)
			}
		}
	})
}
