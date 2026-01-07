package websocket

import (
	"context"
	"forum/internal/testutil"
	"testing"
)

//--------------------------------------------------------------------------------------|

func TestSqlChatRepository(t *testing.T) {
	schema := `
	CREATE TABLE IF NOT EXISTS users (id INTEGER PRIMARY KEY AUTOINCREMENT, username TEXT UNIQUE);
	CREATE TABLE IF NOT EXISTS messages (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		sender_id INTEGER NOT NULL,
		receiver_id INTEGER NOT NULL,
		body TEXT NOT NULL,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
	`
	db := testutil.SetupDB(t, schema)
	defer db.Close()

	// Seed users
	_, _ = db.Exec("INSERT INTO users (id, username) VALUES (1, 'alice'), (2, 'bob')")

	repo := NewChatRepository(db)
	ctx := context.Background()

	t.Run("Save and Get Messages", func(t *testing.T) {
		msg, err := repo.SaveMessage(ctx, 1, 2, "Hello Bob")
		if err != nil {
			t.Fatalf("SaveMessage failed: %v", err)
		}
		if msg.Username != "alice" {
			t.Errorf("Expected username 'alice', got '%s'", msg.Username)
		}

		msgs, err := repo.GetMessages(ctx, 1, 2, 10, 0)
		if err != nil {
			t.Fatalf("GetMessages failed: %v", err)
		}
		if len(msgs) != 1 {
			t.Fatalf("Expected 1 message, got %d", len(msgs))
		}
		if msgs[0].Body != "Hello Bob" {
			t.Errorf("Expected body 'Hello Bob', got '%s'", msgs[0].Body)
		}
	})
}
