package categories

import (
	"context"
	"forum/internal/models"
	"forum/internal/testutil"
	"forum/internal/web"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
)

//--------------------------------------------------------------------------------------|

type MockRepository struct {
	GetCategoriesFunc  func(ctx context.Context) ([]models.Category, error)
	CreateCategoryFunc func(ctx context.Context, name string) (*models.Category, error)
}

//--------------------------------------------------------------------------------------|

func (m *MockRepository) GetCategories(ctx context.Context) ([]models.Category, error) {
	return m.GetCategoriesFunc(ctx)
}

func (m *MockRepository) CreateCategory(ctx context.Context, name string) (*models.Category, error) {
	return m.CreateCategoryFunc(ctx, name)
}

//--------------------------------------------------------------------------------------|

//--------------------------------------------------------------------------------------|

func TestHandler_List(t *testing.T) {
	tempDir, ts := testutil.SetupTemplates(t)
	defer os.RemoveAll(tempDir)

	mockRepo := &MockRepository{
		GetCategoriesFunc: func(ctx context.Context) ([]models.Category, error) {
			return []models.Category{{ID: 1, Name: "General"}}, nil
		},
	}

	h := &Handler{
		Repo:      mockRepo,
		Templates: ts,
	}

	req := httptest.NewRequest("GET", "/categories", nil)
	req.Header.Set("Accept", "application/json")
	w := httptest.NewRecorder()
	wrapped := web.NewAppHandler(ts, h.List)
	wrapped(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("List status = %v, want %v", w.Code, http.StatusOK)
	}
}

//--------------------------------------------------------------------------------------|

func TestHandler_Create(t *testing.T) {
	tempDir, ts := testutil.SetupTemplates(t)
	defer os.RemoveAll(tempDir)

	mockRepo := &MockRepository{
		CreateCategoryFunc: func(ctx context.Context, name string) (*models.Category, error) {
			if name == "Duplicate" {
				return nil, models.ErrUniqueConstraint
			}
			return &models.Category{ID: 1, Name: name}, nil
		},
	}

	h := &Handler{
		Repo:      mockRepo,
		Templates: ts,
	}

	t.Run("GET Fallback", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/categories/create", nil)
		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(ts, h.Create)
		wrapped(w, req)

		if w.Code != http.StatusOK && w.Code != http.StatusNotFound {
			t.Errorf("GET /categories/create status = %v, want 200 or 404", w.Code)
		}
	})

	t.Run("POST Success", func(t *testing.T) {
		form := url.Values{}
		form.Add("name", "New Category")

		req := httptest.NewRequest("POST", "/categories/create", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(ts, h.Create)
		wrapped(w, req)

		if w.Code != http.StatusSeeOther {
			t.Errorf("POST /categories/create status = %v, want %v", w.Code, http.StatusSeeOther)
		}
	})

	t.Run("POST Validation Error", func(t *testing.T) {
		form := url.Values{}
		form.Add("name", "") // Empty name

		req := httptest.NewRequest("POST", "/categories/create", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Accept", "application/json")
		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(ts, h.Create)
		wrapped(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("POST /categories/create validation error status = %v, want %v", w.Code, http.StatusOK)
		}
	})

	t.Run("POST Duplicate", func(t *testing.T) {
		form := url.Values{}
		form.Add("name", "Duplicate")

		req := httptest.NewRequest("POST", "/categories/create", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Accept", "application/json")
		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(ts, h.Create)
		wrapped(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("POST /categories/create duplicate status = %v, want %v", w.Code, http.StatusOK)
		}
	})
}
