package audit

import (
	"context"
	"database/sql"
	"forum/internal/models"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

//--------------------------------------------------------------------------------------|

func setupTestDB(t *testing.T) *sql.DB {
	db, err := sql.Open("sqlite3", ":memory:?_foreign_keys=on")
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}

	_, err = db.Exec(`
		CREATE TABLE users (id INTEGER PRIMARY KEY);
		CREATE TABLE audit_logs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER,
			action TEXT NOT NULL,
			target_type TEXT,
			target_id INTEGER,
			details TEXT,
			ip_address TEXT,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL
		);
	`)
	if err != nil {
		t.Fatalf("failed to create schema: %v", err)
	}

	return db
}

//--------------------------------------------------------------------------------------|

func TestSqlRepository_Log(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewRepository(db)
	ctx := context.Background()

	// Satisfy foreign key constraint
	_, _ = db.Exec("INSERT INTO users (id) VALUES (1)")

	userID := 1
	action := "test_action"
	targetType := "post"
	targetID := 10
	details := "test details"
	ip := "127.0.0.1"

	entry := &models.AuditLog{
		UserID:     &userID,
		Action:     action,
		TargetType: &targetType,
		TargetID:   &targetID,
		Details:    &details,
		IPAddress:  &ip,
	}

	err := repo.Log(ctx, entry)
	if err != nil {
		t.Errorf("Log() error = %v", err)
	}

	// Verify persistence
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM audit_logs").Scan(&count)
	if err != nil {
		t.Fatalf("failed to query count: %v", err)
	}
	if count != 1 {
		t.Errorf("expected 1 log entry, got %d", count)
	}
}

//--------------------------------------------------------------------------------------|

func TestSqlRepository_GetLogs(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewRepository(db)
	ctx := context.Background()

	// Seed some logs
	for i := 1; i <= 5; i++ {
		action := "action"
		_ = repo.Log(ctx, &models.AuditLog{Action: action})
	}

	t.Run("Pagination", func(t *testing.T) {
		logs, err := repo.GetLogs(ctx, 2, 0)
		if err != nil {
			t.Fatalf("GetLogs() error = %v", err)
		}
		if len(logs) != 2 {
			t.Errorf("expected 2 logs, got %d", len(logs))
		}
	})

	t.Run("Offset", func(t *testing.T) {
		logs, err := repo.GetLogs(ctx, 2, 4)
		if err != nil {
			t.Fatalf("GetLogs() error = %v", err)
		}
		if len(logs) != 1 {
			t.Errorf("expected 1 log, got %d", len(logs))
		}
	})
}
