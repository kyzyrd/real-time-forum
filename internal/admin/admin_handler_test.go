package admin

import (
	"context"
	"forum/internal/comments"
	"forum/internal/models"
	"forum/internal/posts"
	"forum/internal/web"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

//--------------------------------------------------------------------------------------|

type MockRepository struct {
	Repository
	GetPendingModRequestsFunc func(ctx context.Context) ([]models.ModeratorRequest, error)
	GetPendingReportsFunc     func(ctx context.Context) ([]models.Report, error)
	UpdateUserRoleFunc        func(ctx context.Context, userID int, role string) error
	ResolveModRequestFunc     func(ctx context.Context, userID int, status string) error
	ResolveReportFunc         func(ctx context.Context, reportID int, status string) error
}

func (m *MockRepository) GetPendingModRequests(ctx context.Context) ([]models.ModeratorRequest, error) {
	if m.GetPendingModRequestsFunc != nil {
		return m.GetPendingModRequestsFunc(ctx)
	}
	return nil, nil
}
func (m *MockRepository) GetPendingReports(ctx context.Context) ([]models.Report, error) {
	if m.GetPendingReportsFunc != nil {
		return m.GetPendingReportsFunc(ctx)
	}
	return nil, nil
}
func (m *MockRepository) UpdateUserRole(ctx context.Context, userID int, role string) error {
	if m.UpdateUserRoleFunc != nil {
		return m.UpdateUserRoleFunc(ctx, userID, role)
	}
	return nil
}
func (m *MockRepository) ResolveModRequest(ctx context.Context, userID int, status string) error {
	if m.ResolveModRequestFunc != nil {
		return m.ResolveModRequestFunc(ctx, userID, status)
	}
	return nil
}
func (m *MockRepository) ResolveReport(ctx context.Context, reportID int, status string) error {
	if m.ResolveReportFunc != nil {
		return m.ResolveReportFunc(ctx, reportID, status)
	}
	return nil
}

//--------------------------------------------------------------------------------------|

type MockPostsRepo struct {
	posts.Repository
	GetPendingPostsFunc func(ctx context.Context) ([]models.Post, error)
}

func (m *MockPostsRepo) GetPendingPosts(ctx context.Context) ([]models.Post, error) {
	if m.GetPendingPostsFunc != nil {
		return m.GetPendingPostsFunc(ctx)
	}
	return nil, nil
}
func (m *MockPostsRepo) ApprovePost(ctx context.Context, id int) error { return nil }
func (m *MockPostsRepo) RejectPost(ctx context.Context, id int) error  { return nil }

//--------------------------------------------------------------------------------------|

type MockCommentsRepo struct {
	comments.Repository
	GetPendingCommentsFunc func(ctx context.Context) ([]models.Comment, error)
}

func (m *MockCommentsRepo) GetPendingComments(ctx context.Context) ([]models.Comment, error) {
	if m.GetPendingCommentsFunc != nil {
		return m.GetPendingCommentsFunc(ctx)
	}
	return nil, nil
}
func (m *MockCommentsRepo) ApproveComment(ctx context.Context, id int) error { return nil }
func (m *MockCommentsRepo) RejectComment(ctx context.Context, id int) error  { return nil }

//--------------------------------------------------------------------------------------|

func TestHandler_Dashboard(t *testing.T) {

	mockRepo := &MockRepository{
		GetPendingModRequestsFunc: func(ctx context.Context) ([]models.ModeratorRequest, error) {
			return []models.ModeratorRequest{}, nil
		},
		GetPendingReportsFunc: func(ctx context.Context) ([]models.Report, error) {
			return []models.Report{}, nil
		},
	}

	mockPosts := &MockPostsRepo{
		GetPendingPostsFunc: func(ctx context.Context) ([]models.Post, error) {
			return []models.Post{}, nil
		},
	}
	mockCommentRepo := &MockCommentsRepo{
		GetPendingCommentsFunc: func(ctx context.Context) ([]models.Comment, error) {
			return []models.Comment{}, nil
		},
	}

	h := &Handler{
		Repo:         mockRepo,
		PostsRepo:    mockPosts,
		CommentsRepo: mockCommentRepo,
	}

	req := httptest.NewRequest("GET", "/admin", nil)
	req.Header.Set("Accept", "application/json")
	ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: 1, Role: models.RoleAdmin})
	req = req.WithContext(ctx)

	w := httptest.NewRecorder()
	wrapped := web.NewAppHandler(h.Dashboard)
	wrapped(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Dashboard status = %v, want %v", w.Code, http.StatusOK)
	}
}

//--------------------------------------------------------------------------------------|

func TestHandler_PromoteUser(t *testing.T) {

	mockRepo := &MockRepository{
		ResolveModRequestFunc: func(ctx context.Context, userID int, status string) error {
			return nil
		},
		UpdateUserRoleFunc: func(ctx context.Context, userID int, role string) error {
			return nil
		},
	}

	h := &Handler{
		Repo: mockRepo,
	}

	form := url.Values{}
	form.Add("user_id", "1")

	req := httptest.NewRequest("POST", "/admin/promote", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: 1, Role: models.RoleAdmin})
	req = req.WithContext(ctx)

	w := httptest.NewRecorder()
	wrapped := web.NewAppHandler(h.PromoteUser) // Changed h.Templates to ts
	wrapped(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("PromoteUser status = %v, want %v", w.Code, http.StatusOK)
	}
}

//--------------------------------------------------------------------------------------|

func TestHandler_ApproveRejectContent(t *testing.T) {

	h := &Handler{
		PostsRepo:    &MockPostsRepo{},
		CommentsRepo: &MockCommentsRepo{},
	}

	tests := []struct {
		name    string
		handler web.AppHandler
		idParam string
	}{
		{"Approve Post", h.ApprovePost, "post_id"},
		{"Reject Post", h.RejectPost, "post_id"},
		{"Approve Comment", h.ApproveComment, "comment_id"},
		{"Reject Comment", h.RejectComment, "comment_id"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			form := url.Values{}
			form.Add(tt.idParam, "1")

			req := httptest.NewRequest("POST", "/admin/action", strings.NewReader(form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: 1, Role: models.RoleAdmin})
			req = req.WithContext(ctx)

			w := httptest.NewRecorder()
			wrapped := web.NewAppHandler(tt.handler)
			wrapped(w, req)

			if w.Code != http.StatusOK {
				t.Errorf("%s status = %v, want %v", tt.name, w.Code, http.StatusOK)
			}
		})
	}
}

//--------------------------------------------------------------------------------------|

func TestHandler_ResolveReport(t *testing.T) {

	mockRepo := &MockRepository{
		ResolveReportFunc: func(ctx context.Context, reportID int, status string) error {
			return nil
		},
	}

	h := &Handler{
		Repo:         mockRepo,
		PostsRepo:    &MockPostsRepo{},
		CommentsRepo: &MockCommentsRepo{},
	}

	t.Run("Dismiss Report", func(t *testing.T) {
		form := url.Values{}
		form.Add("report_id", "1")
		form.Add("action", "dismiss")

		req := httptest.NewRequest("POST", "/admin/reports/resolve", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: 1, Role: models.RoleAdmin})
		req = req.WithContext(ctx)

		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(h.ResolveReport)
		wrapped(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("ResolveReport status = %v, want %v", w.Code, http.StatusOK)
		}
	})

	t.Run("Accept Report", func(t *testing.T) {
		form := url.Values{}
		form.Add("report_id", "1")
		form.Add("action", "accept")
		form.Add("target_type", models.TargetPost)
		form.Add("target_id", "10")

		req := httptest.NewRequest("POST", "/admin/reports/resolve", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: 1, Role: models.RoleAdmin})
		req = req.WithContext(ctx)

		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(h.ResolveReport)
		wrapped(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("ResolveReport status = %v, want %v", w.Code, http.StatusOK)
		}
	})

	t.Run("Invalid Report ID", func(t *testing.T) {
		form := url.Values{}
		form.Add("report_id", "abc") // web.FormInt should return 0
		req := httptest.NewRequest("POST", "/admin/reports/resolve", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: 1, Role: models.RoleAdmin})
		req = req.WithContext(ctx)

		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(h.ResolveReport)
		wrapped(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("ResolveReport invalid ID status = %v, want %v", w.Code, http.StatusBadRequest)
		}
	})
}

//--------------------------------------------------------------------------------------|

func TestHandler_Dashboard_Roles(t *testing.T) {
	mockRepo := &MockRepository{
		GetPendingModRequestsFunc: func(ctx context.Context) ([]models.ModeratorRequest, error) { return nil, nil },
		GetPendingReportsFunc:     func(ctx context.Context) ([]models.Report, error) { return nil, nil },
	}
	h := &Handler{
		Repo:         mockRepo,
		PostsRepo:    &MockPostsRepo{GetPendingPostsFunc: func(ctx context.Context) ([]models.Post, error) { return nil, nil }},
		CommentsRepo: &MockCommentsRepo{GetPendingCommentsFunc: func(ctx context.Context) ([]models.Comment, error) { return nil, nil }},
	}

	t.Run("Moderator Role", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/admin", nil)
		ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: 1, Role: models.RoleModerator})
		req = req.WithContext(ctx)

		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(h.Dashboard)
		wrapped(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Dashboard moderator status = %v, want %v", w.Code, http.StatusOK)
		}
	})
}

//--------------------------------------------------------------------------------------|

func TestHandler_PromoteUser_Errors(t *testing.T) {
	h := &Handler{Repo: &MockRepository{}}

	t.Run("Invalid User ID", func(t *testing.T) {
		form := url.Values{}
		req := httptest.NewRequest("POST", "/admin/promote", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: 1, Role: models.RoleAdmin})
		req = req.WithContext(ctx)

		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(h.PromoteUser)
		wrapped(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("PromoteUser invalid ID status = %v, want %v", w.Code, http.StatusBadRequest)
		}
	})
}
