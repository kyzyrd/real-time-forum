// Package categories provides functionality for managing post categories
// including creation, listing, and assignment to posts.
package categories

import (
	"context"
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

// TestHandler_List verifies that the categories endpoint returns a correct list of categories.
func TestHandler_List(t *testing.T) {

	mockRepo := &testutil.MockCategoriesRepo{
		GetCategoriesFunc: func(ctx context.Context) ([]models.Category, error) {
			return []models.Category{{ID: testutil.TestCategoryID, Name: "General"}}, nil
		},
	}

	h := &Handler{
		Repo: mockRepo,
	}

	req := httptest.NewRequest("GET", "/categories", nil)
	req.Header.Set("Accept", "application/json")
	w := httptest.NewRecorder()
	wrapped := web.NewAppHandler(h.List)
	wrapped(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("List status = %v, want %v", w.Code, http.StatusOK)
	}
}

//--------------------------------------------------------------------------------------|

// TestHandler_Create tests the category creation process, including successful creation,
// input validation failure, and duplicate name handling.
func TestHandler_Create(t *testing.T) {

	mockRepo := &testutil.MockCategoriesRepo{
		CreateCategoryFunc: func(ctx context.Context, name string) (*models.Category, error) {
			if name == "Duplicate" {
				return nil, models.ErrUniqueConstraint
			}
			return &models.Category{ID: testutil.TestCategoryID, Name: name}, nil
		},
	}

	h := &Handler{
		Repo: mockRepo,
	}

	t.Run("GET Fallback", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/categories/create", nil)
		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(web.SPAOrAPI(h.Create))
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
		wrapped := web.NewAppHandler(h.Create)
		wrapped(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("POST /categories/create status = %v, want %v", w.Code, http.StatusOK)
		}
	})

	t.Run("POST Validation Error", func(t *testing.T) {
		form := url.Values{}
		form.Add("name", "") // Empty name

		req := httptest.NewRequest("POST", "/categories/create", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Accept", "application/json")
		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(h.Create)
		wrapped(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("POST /categories/create validation error status = %v, want %v", w.Code, http.StatusBadRequest)
		}
	})

	t.Run("POST Duplicate", func(t *testing.T) {
		form := url.Values{}
		form.Add("name", "Duplicate")

		req := httptest.NewRequest("POST", "/categories/create", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Accept", "application/json")
		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(h.Create)
		wrapped(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("POST /categories/create duplicate status = %v, want %v", w.Code, http.StatusBadRequest)
		}
	})
}
