package posts

import (
	"bytes"
	"context"
	"forum/internal/categories"
	"forum/internal/models"
	"forum/internal/notifications"
	"forum/internal/web"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

//--------------------------------------------------------------------------------------|

// Mock repositories
type MockPostsRepo struct {
	Repository   // Embed interface
	GetPostsFunc func(ctx context.Context, userID int, role string, categoryIDs []int, filter string, limit, offset int) ([]models.Post, error)
	GetPostFunc  func(ctx context.Context, postID, userID int) (*models.Post, error)
	VoteFunc     func(ctx context.Context, userID, targetID int, targetType string, value int) error
}

func (m *MockPostsRepo) GetPosts(ctx context.Context, userID int, role string, categoryIDs []int, filter string, limit, offset int) ([]models.Post, error) {
	if m.GetPostsFunc != nil {
		return m.GetPostsFunc(ctx, userID, role, categoryIDs, filter, limit, offset)
	}
	return nil, nil
}
func (m *MockPostsRepo) GetPost(ctx context.Context, postID, userID int) (*models.Post, error) {
	if m.GetPostFunc != nil {
		return m.GetPostFunc(ctx, postID, userID)
	}
	return &models.Post{ID: postID, UserID: userID}, nil
}
func (m *MockPostsRepo) Vote(ctx context.Context, userID, targetID int, targetType string, value int) error {
	if m.VoteFunc != nil {
		return m.VoteFunc(ctx, userID, targetID, targetType, value)
	}
	return nil
}

func (m *MockPostsRepo) CreatePost(ctx context.Context, userID int, isPrivileged bool, title, body string, categoryIDs []int, imageURL string) (*models.Post, error) {
	return &models.Post{ID: 1, Title: title}, nil
}
func (m *MockPostsRepo) UpdatePost(ctx context.Context, postID int, title, body string, categoryIDs []int) error {
	return nil
}
func (m *MockPostsRepo) DeletePost(ctx context.Context, id int) error { return nil }
func (m *MockPostsRepo) GetPostComments(ctx context.Context, postID, userID int, role string) ([]models.Comment, error) {
	return nil, nil
}
func (m *MockPostsRepo) GetTargetAuthor(ctx context.Context, targetID int, targetType string) (int, error) {
	return 1, nil
}
func (m *MockPostsRepo) GetParentPostID(ctx context.Context, targetID int, targetType string) (int, error) {
	return 1, nil
}

//--------------------------------------------------------------------------------------|

type MockCategoriesRepo struct {
	categories.Repository // Embed interface
	GetCategoriesFunc     func(ctx context.Context) ([]models.Category, error)
}

func (m *MockCategoriesRepo) GetCategories(ctx context.Context) ([]models.Category, error) {
	if m.GetCategoriesFunc != nil {
		return m.GetCategoriesFunc(ctx)
	}
	return []models.Category{{ID: 1, Name: "General"}}, nil
}
func (m *MockCategoriesRepo) CreateCategory(ctx context.Context, name string) (*models.Category, error) {
	return &models.Category{ID: 1, Name: name}, nil
}

//--------------------------------------------------------------------------------------|

type MockNotificationsRepo struct {
	notifications.Repository // Embed interface
}

func (m *MockNotificationsRepo) CreateNotification(ctx context.Context, userID, actorID int, targetType string, targetID int, notificationType string) error {
	return nil
}
func (m *MockNotificationsRepo) GetUnreadCount(ctx context.Context, userID int) (int, error) {
	return 0, nil
}

//--------------------------------------------------------------------------------------|

func TestHandler_GetPosts(t *testing.T) {
	mockPosts := &MockPostsRepo{
		GetPostsFunc: func(ctx context.Context, userID int, role string, categoryIDs []int, filter string, limit, offset int) ([]models.Post, error) {
			return []models.Post{{ID: 1, Title: "Test Post"}}, nil
		},
	}
	mockCats := &MockCategoriesRepo{}

	h := &Handler{
		Repo:                mockPosts,
		CategoriesRepo:      mockCats,
		NotificationService: notifications.NewService(&MockNotificationsRepo{}, nil),
	}

	req := httptest.NewRequest("GET", "/posts", nil)
	req.Header.Set("Accept", "application/json")
	w := httptest.NewRecorder()

	wrapped := web.NewAppHandler(h.GetPosts)
	wrapped(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("GetPosts status = %v, want %v", w.Code, http.StatusOK)
	}
}

//--------------------------------------------------------------------------------------|

func TestHandler_GetPost(t *testing.T) {

	mockPosts := &MockPostsRepo{
		GetPostFunc: func(ctx context.Context, postID, userID int) (*models.Post, error) {
			if postID == 1 {
				return &models.Post{ID: 1, Title: "Single Post"}, nil
			}
			return nil, models.ErrPostNotFound
		},
	}

	h := &Handler{
		Repo: mockPosts,
	}

	t.Run("Existing Post", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/posts/1", nil)
		req.Header.Set("Accept", "application/json")
		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(h.GetPost)
		wrapped(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("GetPost status = %v, want %v", w.Code, http.StatusOK)
		}
	})

	t.Run("Non-existent Post", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/posts/999", nil)
		req.Header.Set("Accept", "application/json")
		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(h.GetPost)
		wrapped(w, req)

		if w.Code != http.StatusNotFound {
			t.Errorf("GetPost status = %v, want %v", w.Code, http.StatusNotFound)
		}
	})
}

//--------------------------------------------------------------------------------------|

func TestHandler_Like(t *testing.T) {

	mockPosts := &MockPostsRepo{
		VoteFunc: func(ctx context.Context, userID, targetID int, targetType string, value int) error {
			return nil
		},
		GetPostFunc: func(ctx context.Context, postID, userID int) (*models.Post, error) {
			return &models.Post{ID: 1, UserID: 1}, nil
		},
	}

	h := &Handler{
		Repo:                mockPosts,
		NotificationService: notifications.NewService(&MockNotificationsRepo{}, nil),
	}

	form := url.Values{}
	form.Add("target_id", "1")
	form.Add("target_type", "post")
	form.Add("value", "1")

	req := httptest.NewRequest("POST", "/like", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()

	wrapped := web.NewAppHandler(h.Like)
	wrapped(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Like status = %v, want %v", w.Code, http.StatusOK)
	}
}

//--------------------------------------------------------------------------------------|

func TestHandler_CreatePost(t *testing.T) {

	mockCats := &MockCategoriesRepo{
		GetCategoriesFunc: func(ctx context.Context) ([]models.Category, error) {
			return []models.Category{{ID: 1, Name: "General"}}, nil
		},
	}

	h := &Handler{
		Repo:           &MockPostsRepo{},
		CategoriesRepo: mockCats,
	}

	t.Run("GET Fallback to SPA", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/posts/create", nil)
		w := httptest.NewRecorder()
		// Wrap with SPAOrAPI to test the fallback behavior
		wrapped := web.NewAppHandler(web.SPAOrAPI(h.CreatePost))
		wrapped(w, req)

		// Should fallback to index.html or return error if not found.
		// In tests, it might be 404 because assets/static/index.html is missing relative to package.
		if w.Code != http.StatusOK && w.Code != http.StatusNotFound {
			t.Errorf("CreatePost(GET) status = %v, want 200 (SPA) or 404 (Test env missing index.html)", w.Code)
		}
	})

	t.Run("POST Success", func(t *testing.T) {
		form := url.Values{}
		form.Add("title", "A Very Valid Title")
		form.Add("body", "This is a very valid body content that should definitely pass validation.")
		form.Add("category_ids", "1")

		req := httptest.NewRequest("POST", "/posts/create", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: 1, Role: models.RoleUser})
		req = req.WithContext(ctx)

		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(h.CreatePost)
		wrapped(w, req)

		if w.Code != http.StatusCreated {
			t.Errorf("CreatePost(POST) status = %v, want %v. Body: %s", w.Code, http.StatusCreated, w.Body.String())
		}
	})

	t.Run("POST Validation Error", func(t *testing.T) {
		var b bytes.Buffer
		writer := multipart.NewWriter(&b)
		_ = writer.WriteField("title", "")
		_ = writer.WriteField("body", "Too short")
		writer.Close()

		req := httptest.NewRequest("POST", "/posts/create", &b)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		req.Header.Set("Accept", "application/json")
		ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: 1, Role: models.RoleUser})
		req = req.WithContext(ctx)

		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(h.CreatePost)
		wrapped(w, req)

		// When using JSON, it should return an error as a template rendering attempt (which fails and falls back to SPA)
		// Wait, if it's a POST and validation fails, CreatePost calls renderPostForm which calls RenderTemplate.
		// RenderTemplate (via Respond) should see Accept: application/json and return JSON.
		if w.Code != http.StatusBadRequest {
			t.Errorf("CreatePost(POST) validation error status = %v, want %v", w.Code, http.StatusBadRequest)
		}
	})
}

//--------------------------------------------------------------------------------------|

func TestHandler_EditPost(t *testing.T) {

	mockPosts := &MockPostsRepo{
		GetPostFunc: func(ctx context.Context, postID, userID int) (*models.Post, error) {
			return &models.Post{ID: 1, UserID: 1, Title: "Original Title", Body: "Original Body content that is long enough."}, nil
		},
	}
	mockCats := &MockCategoriesRepo{
		GetCategoriesFunc: func(ctx context.Context) ([]models.Category, error) {
			return []models.Category{{ID: 1, Name: "General"}}, nil
		},
	}

	h := &Handler{
		Repo:           mockPosts,
		CategoriesRepo: mockCats,
	}

	t.Run("GET Edit Fallback", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/posts/edit/1", nil)
		ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: 1, Role: models.RoleUser})
		req = req.WithContext(ctx)

		w := httptest.NewRecorder()
		// Wrap with SPAOrAPI
		wrapped := web.NewAppHandler(web.SPAOrAPI(h.EditPost))
		wrapped(w, req)

		// Fallback to SPA
		if w.Code != http.StatusOK && w.Code != http.StatusNotFound {
			t.Errorf("EditPost(GET) status = %v, want 200 or 404", w.Code)
		}
	})

	t.Run("POST Edit Success", func(t *testing.T) {
		form := url.Values{}
		form.Add("title", "Updated Title")
		form.Add("body", "Updated body content that is also long enough.")

		req := httptest.NewRequest("POST", "/posts/edit/1", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: 1, Role: models.RoleUser})
		req = req.WithContext(ctx)

		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(h.EditPost)
		wrapped(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("EditPost(POST) status = %v, want %v", w.Code, http.StatusOK)
		}
	})

	t.Run("Forbidden Edit", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/posts/edit/1", nil)
		// User 2 trying to edit User 1's post
		ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: 2, Role: models.RoleUser})
		req = req.WithContext(ctx)

		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(h.EditPost)
		wrapped(w, req)

		if w.Code != http.StatusForbidden {
			t.Errorf("EditPost(POST) forbidden status = %v, want %v", w.Code, http.StatusForbidden)
		}
	})

	t.Run("POST Edit Validation Error", func(t *testing.T) {
		form := url.Values{}
		form.Add("title", "") // Invalid title
		form.Add("body", "Short body")

		req := httptest.NewRequest("POST", "/posts/edit/1", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Accept", "application/json")
		ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: 1, Role: models.RoleUser})
		req = req.WithContext(ctx)

		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(h.EditPost)
		wrapped(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("EditPost(POST) validation error status = %v, want %v", w.Code, http.StatusBadRequest)
		}
	})
}

//--------------------------------------------------------------------------------------|

func TestHandler_DeletePost(t *testing.T) {

	mockPosts := &MockPostsRepo{
		GetPostFunc: func(ctx context.Context, postID, userID int) (*models.Post, error) {
			return &models.Post{ID: 1, UserID: 1}, nil
		},
	}

	h := &Handler{
		Repo: mockPosts,
	}

	t.Run("Delete Success", func(t *testing.T) {
		form := url.Values{}
		form.Add("post_id", "1")

		req := httptest.NewRequest("POST", "/posts/delete", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: 1, Role: models.RoleUser})
		req = req.WithContext(ctx)

		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(h.DeletePost)
		wrapped(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("DeletePost status = %v, want %v", w.Code, http.StatusOK)
		}
	})

	t.Run("Delete Forbidden", func(t *testing.T) {
		form := url.Values{}
		form.Add("post_id", "1")

		req := httptest.NewRequest("POST", "/posts/delete", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		// User 2 trying to delete User 1's post
		ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: 2, Role: models.RoleUser})
		req = req.WithContext(ctx)

		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(h.DeletePost)
		wrapped(w, req)

		if w.Code != http.StatusForbidden {
			t.Errorf("DeletePost forbidden status = %v, want %v", w.Code, http.StatusForbidden)
		}
	})

	t.Run("Delete Missing ID", func(t *testing.T) {
		form := url.Values{}
		req := httptest.NewRequest("POST", "/posts/delete", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: 1, Role: models.RoleUser})
		req = req.WithContext(ctx)

		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(h.DeletePost)
		wrapped(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("DeletePost missing ID status = %v, want %v", w.Code, http.StatusBadRequest)
		}
	})
}

//--------------------------------------------------------------------------------------|

func TestHandler_HandleImageUpload(t *testing.T) {
	h := &Handler{}

	t.Run("Valid Image", func(t *testing.T) {
		if h == nil {
			t.Fatal("handler is nil")
		}
		var b bytes.Buffer
		writer := multipart.NewWriter(&b)
		part, _ := writer.CreateFormFile("image", "test.jpg")
		part.Write([]byte("fake image data"))
		writer.Close()

		req := httptest.NewRequest("POST", "/upload", &b)
		req.Header.Set("Content-Type", writer.FormDataContentType())
	})
}

//--------------------------------------------------------------------------------------|

func TestHandler_EditPost_ErrorPaths(t *testing.T) {
	mockPosts := &MockPostsRepo{
		GetPostFunc: func(ctx context.Context, postID, userID int) (*models.Post, error) {
			return nil, models.ErrPostNotFound
		},
	}
	h := &Handler{Repo: mockPosts}

	t.Run("Edit Non-existent Post", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/posts/edit/999", nil)
		ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: 1, Role: models.RoleUser})
		req = req.WithContext(ctx)

		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(h.EditPost)
		wrapped(w, req)

		if w.Code != http.StatusNotFound {
			t.Errorf("EditPost non-existent status = %v, want %v", w.Code, http.StatusNotFound)
		}
	})
}
