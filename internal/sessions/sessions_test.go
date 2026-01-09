package sessions

import (
	"context"
	"forum/internal/testutil"
	"testing"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

//--------------------------------------------------------------------------------------|

func TestSessionManager(t *testing.T) {
	db, cleanup := testutil.SetupTestDBWithData(t)
	defer cleanup()

	sm := NewSessionManager(db, 1*time.Hour)
	ctx := context.Background()
	userID := testutil.TestUserID

	// Test CreateSession
	session, err := sm.CreateSession(ctx, userID)
	if err != nil {
		t.Fatalf("CreateSession() error = %v", err)
	}
	if session.UserID != userID {
		t.Errorf("session.UserID = %d, want %d", session.UserID, userID)
	}

	// Test GetSession
	retrieved, err := sm.GetSession(ctx, session.ID)
	if err != nil {
		t.Fatalf("GetSession() error = %v", err)
	}
	if retrieved.ID != session.ID {
		t.Errorf("retrieved.ID = %s, want %s", retrieved.ID, session.ID)
	}

	// Test GetSession expired
	smExpired := NewSessionManager(db, -1*time.Hour)
	expiredSession, _ := smExpired.CreateSession(ctx, userID)
	_, err = sm.GetSession(ctx, expiredSession.ID)
	if err == nil {
		t.Error("GetSession() for expired session should return error")
	}

	// Test DeleteSession
	err = sm.DeleteSession(ctx, session.ID)
	if err != nil {
		t.Fatalf("DeleteSession() error = %v", err)
	}

	_, err = sm.GetSession(ctx, session.ID)
	if err == nil {
		t.Error("GetSession() after DeleteSession should return error")
	}
}

//--------------------------------------------------------------------------------------|

func TestNewSessionManager(t *testing.T) {
	sm := NewSessionManager(nil, 0)
	if sm.ttl != DefaultSessionTTL {
		t.Errorf("ttl = %v, want %v", sm.ttl, DefaultSessionTTL)
	}
}
