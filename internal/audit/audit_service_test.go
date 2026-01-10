// Package audit provides functionality for logging and retrieving administrative
// and user actions for accountability and security tracking.
package audit

import (
	"context"
	"forum/internal/models"
	"forum/internal/testutil"
	"net/http/httptest"
	"testing"
)

//--------------------------------------------------------------------------------------|

// TestService_Log tests the Log method of the audit Service, ensuring valid entries
// are passed to the repository and optional fields are handled correctly.
func TestService_Log(t *testing.T) {
	t.Run("Basic logging", func(t *testing.T) {
		var capturedEntry *models.AuditLog
		mockRepo := &testutil.MockAuditRepo{
			LogFunc: func(ctx context.Context, entry *models.AuditLog) error {
				capturedEntry = entry
				return nil
			},
		}

		svc := NewService(mockRepo)
		req := httptest.NewRequest("POST", "/", nil)
		req.RemoteAddr = "1.2.3.4"

		svc.Log(context.Background(), req, 1, "action", "type", 10, "details")

		if capturedEntry == nil {
			t.Fatal("expected entry to be logged")
		}
		if *capturedEntry.UserID != 1 {
			t.Errorf("expected UserID 1, got %d", *capturedEntry.UserID)
		}
		if capturedEntry.Action != "action" {
			t.Errorf("expected Action 'action', got %s", capturedEntry.Action)
		}
		if *capturedEntry.IPAddress != "1.2.3.4" {
			t.Errorf("expected IP '1.2.3.4', got %s", *capturedEntry.IPAddress)
		}
	})

	t.Run("Null fields", func(t *testing.T) {
		var capturedEntry *models.AuditLog
		mockRepo := &testutil.MockAuditRepo{
			LogFunc: func(ctx context.Context, entry *models.AuditLog) error {
				capturedEntry = entry
				return nil
			},
		}

		svc := NewService(mockRepo)
		svc.Log(context.Background(), nil, 0, "simple_action", "", 0, "")

		if capturedEntry.UserID != nil {
			t.Errorf("expected nil UserID, got %v", *capturedEntry.UserID)
		}
		if capturedEntry.TargetType != nil {
			t.Errorf("expected nil TargetType, got %v", *capturedEntry.TargetType)
		}
		if capturedEntry.TargetID != nil {
			t.Errorf("expected nil TargetID, got %v", *capturedEntry.TargetID)
		}
		if capturedEntry.Details != nil {
			t.Errorf("expected nil Details, got %v", *capturedEntry.Details)
		}
	})

	t.Run("Nil service or repo protection", func(t *testing.T) {
		// Should not panic
		var svc *Service
		svc.Log(context.Background(), nil, 1, "action", "", 0, "")

		svc = NewService(nil)
		svc.Log(context.Background(), nil, 1, "action", "", 0, "")
	})
}

//--------------------------------------------------------------------------------------|

// TestGetIP verifies IP extraction logic, prioritizing X-Forwarded-For headers.
func TestGetIP(t *testing.T) {
	t.Run("X-Forwarded-For", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("X-Forwarded-For", "10.0.0.1")
		if ip := getIP(req); ip != "10.0.0.1" {
			t.Errorf("expected 10.0.0.1, got %s", ip)
		}
	})

	t.Run("RemoteAddr", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/", nil)
		req.RemoteAddr = "1.1.1.1"
		if ip := getIP(req); ip != "1.1.1.1" {
			t.Errorf("expected 1.1.1.1, got %s", ip)
		}
	})

	t.Run("Nil request", func(t *testing.T) {
		if ip := getIP(nil); ip != "" {
			t.Errorf("expected empty string, got %s", ip)
		}
	})
}
