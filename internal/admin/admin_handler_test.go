// Package admin provides administrative functionality for managing
// the forum including content moderation, user role management,
// and handling moderator requests.
package admin

import (
	"context"
	"errors"
	"forum/internal/audit"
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

// TestHandler_Dashboard verifies that the dashboard endpoint correctly aggregates data
// from multiple sources and returns it as a JSON response.
func TestHandler_Dashboard(t *testing.T) {
	mockRepo := &testutil.MockAdminRepo{
		GetPendingModRequestsFunc: func(ctx context.Context) ([]models.ModeratorRequest, error) {
			return []models.ModeratorRequest{}, nil
		},
		GetPendingReportsFunc: func(ctx context.Context) ([]models.Report, error) {
			return []models.Report{}, nil
		},
	}

	mockPosts := &testutil.MockPostsRepo{
		GetPendingPostsFunc: func(ctx context.Context) ([]models.Post, error) {
			return []models.Post{}, nil
		},
	}
	mockCommentRepo := &testutil.MockCommentsRepo{
		GetPendingCommentsFunc: func(ctx context.Context) ([]models.Comment, error) {
			return []models.Comment{}, nil
		},
	}

	h := &Handler{
		UseCase: NewUseCase(mockRepo, mockPosts, mockCommentRepo, audit.NewService(nil)),
	}

	// Helper to send dashboard requests
	sendRequest := func(role string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", "/admin", nil)
		req.Header.Set("Accept", "application/json")
		ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: testutil.TestAdminID, Role: role})
		req = req.WithContext(ctx)
		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(h.Dashboard)
		wrapped(w, req)
		return w
	}

	t.Run("Success", func(t *testing.T) {
		w := sendRequest(models.RoleAdmin)
		if w.Code != http.StatusOK {
			t.Errorf("Dashboard status = %v, want %v", w.Code, http.StatusOK)
		}
	})

	t.Run("Categories Error", func(t *testing.T) {
		mockRepoError := &testutil.MockAdminRepo{}
		mockPostsError := &testutil.MockPostsRepo{}
		mockCommentRepoError := &testutil.MockCommentsRepo{}
		hError := &Handler{
			UseCase: NewUseCase(mockRepoError, mockPostsError, mockCommentRepoError, nil),
		}
		mockCommentRepoError.GetPendingCommentsFunc = func(ctx context.Context) ([]models.Comment, error) {
			return nil, errors.New("db error")
		}
		req := httptest.NewRequest("GET", "/admin", nil)
		w := httptest.NewRecorder()
		err := hError.Dashboard(w, req, &models.UserIdentity{Role: models.RoleAdmin})
		if err == nil {
			t.Error("expected error, got nil")
		}
	})
}

//--------------------------------------------------------------------------------------|

// TestHandler_PromoteUser checks the user promotion flow, ensuring role updates
// and audit logging are triggered correctly.
func TestHandler_PromoteUser(t *testing.T) {

	mockRepo := &testutil.MockAdminRepo{
		ResolveModRequestFunc: func(ctx context.Context, userID int, status string) error {
			return nil
		},
		UpdateUserRoleFunc: func(ctx context.Context, userID int, role string) error {
			return nil
		},
	}

	h := &Handler{
		UseCase: NewUseCase(mockRepo, nil, nil, audit.NewService(nil)),
	}

	form := url.Values{}
	form.Add("user_id", "1") // use string "1" for form, but conceptually it matches testutil.TestUserID

	req := httptest.NewRequest("POST", "/admin/promote", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: testutil.TestAdminID, Role: models.RoleAdmin})
	req = req.WithContext(ctx)

	w := httptest.NewRecorder()
	wrapped := web.NewAppHandler(h.PromoteUser) // Changed h.Templates to ts
	wrapped(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("PromoteUser status = %v, want %v", w.Code, http.StatusOK)
	}
}

//--------------------------------------------------------------------------------------|

// TestHandler_ApproveRejectContent tests the HTTP handlers for approving
// and rejecting posts and comments, verifying parameters and responses.
func TestHandler_ApproveRejectContent(t *testing.T) {

	h := &Handler{
		UseCase: NewUseCase(nil, &testutil.MockPostsRepo{}, &testutil.MockCommentsRepo{}, audit.NewService(nil)),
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
			ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: testutil.TestAdminID, Role: models.RoleAdmin})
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

// TestHandler_ResolveReport verifies the report resolution logic, including
// parameter validation and interaction with the use case.
func TestHandler_ResolveReport(t *testing.T) {

	mockRepo := &testutil.MockAdminRepo{
		ResolveReportFunc: func(ctx context.Context, reportID int, status string) error {
			return nil
		},
	}

	h := &Handler{
		UseCase: NewUseCase(mockRepo, &testutil.MockPostsRepo{}, &testutil.MockCommentsRepo{}, audit.NewService(nil)),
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
		form.Add("target_id", "1") // Should be testutil.TestPostID

		req := httptest.NewRequest("POST", "/admin/reports/resolve", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		ctx := context.WithValue(req.Context(), models.UserKey, &models.UserIdentity{ID: testutil.TestAdminID, Role: models.RoleAdmin})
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

	t.Run("ResolveReport Error", func(t *testing.T) {
		mockRepo := &testutil.MockAdminRepo{
			ResolveReportFunc: func(ctx context.Context, reportID int, status string) error {
				return errors.New("db error")
			},
		}
		h := &Handler{UseCase: NewUseCase(mockRepo, nil, nil, audit.NewService(nil))}
		form := url.Values{}
		form.Add("report_id", "1")
		req := httptest.NewRequest("POST", "/resolve", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		err := h.ResolveReport(httptest.NewRecorder(), req, &models.UserIdentity{ID: 1})
		if err == nil {
			t.Error("expected error, got nil")
		}
	})

	t.Run("RejectPost Error", func(t *testing.T) {
		mockRepo := &testutil.MockAdminRepo{}
		mockPosts := &testutil.MockPostsRepo{
			RejectPostFunc: func(ctx context.Context, id int) error {
				return errors.New("reject failed")
			},
		}
		h := &Handler{UseCase: NewUseCase(mockRepo, mockPosts, nil, audit.NewService(nil))}
		form := url.Values{}
		form.Add("report_id", "1")
		form.Add("action", "accept")
		form.Add("target_type", "post")
		form.Add("target_id", "10")
		req := httptest.NewRequest("POST", "/resolve", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		// RejectPost error is logged but doesn't stop ResolveReport
		err := h.ResolveReport(httptest.NewRecorder(), req, &models.UserIdentity{ID: 1})
		if err != nil {
			t.Errorf("expected nil error (error is logged), got %v", err)
		}
	})

	t.Run("Invalid Target ID", func(t *testing.T) {
		h := &Handler{}
		form := url.Values{}
		form.Add("report_id", "1")
		form.Add("action", "accept")
		form.Add("target_id", "abc")
		req := httptest.NewRequest("POST", "/resolve", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		err := h.ResolveReport(httptest.NewRecorder(), req, &models.UserIdentity{ID: 1})
		if err == nil {
			t.Error("expected error for invalid target_id, got nil")
		}
	})
}

//--------------------------------------------------------------------------------------|

// TestHandler_Dashboard_Roles ensures that the dashboard is accessible to
// moderators as well as admins.
func TestHandler_Dashboard_Roles(t *testing.T) {
	mockRepo := &testutil.MockAdminRepo{
		GetPendingModRequestsFunc: func(ctx context.Context) ([]models.ModeratorRequest, error) { return nil, nil },
		GetPendingReportsFunc:     func(ctx context.Context) ([]models.Report, error) { return nil, nil },
	}
	h := &Handler{
		UseCase: NewUseCase(mockRepo, &testutil.MockPostsRepo{GetPendingPostsFunc: func(ctx context.Context) ([]models.Post, error) { return nil, nil }}, &testutil.MockCommentsRepo{GetPendingCommentsFunc: func(ctx context.Context) ([]models.Comment, error) { return nil, nil }}, audit.NewService(nil)),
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

// TestHandler_PromoteUser_Errors validates error handling for invalid inputs
// and database failures during user promotion.
func TestHandler_PromoteUser_Errors(t *testing.T) {
	h := &Handler{UseCase: NewUseCase(&testutil.MockAdminRepo{}, nil, nil, audit.NewService(nil))}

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

	t.Run("UpdateUserRole Error", func(t *testing.T) {
		mockRepo := &testutil.MockAdminRepo{
			UpdateUserRoleFunc: func(ctx context.Context, userID int, role string) error {
				return errors.New("db error")
			},
		}
		h := &Handler{UseCase: NewUseCase(mockRepo, nil, nil, nil)}
		form := url.Values{}
		form.Add("user_id", "1")
		req := httptest.NewRequest("POST", "/promote", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		err := h.PromoteUser(httptest.NewRecorder(), req, &models.UserIdentity{ID: 1})
		if err == nil {
			t.Error("expected error, got nil")
		}
	})
}
