package websocket

import (
	"context"
	"forum/internal/testutil"
	"testing"
)

//--------------------------------------------------------------------------------------|

func TestSqlChatRepository(t *testing.T) {
	db, cleanup := testutil.SetupTestDBWithData(t)
	defer cleanup()

	repo := NewChatRepository(db)
	ctx := context.Background()
	aliceID := testutil.TestUserID
	bobID := testutil.TestUserID2

	t.Run("Save and Get Messages", func(t *testing.T) {
		msg, err := repo.SaveMessage(ctx, aliceID, bobID, "Hello Bob")
		if err != nil {
			t.Errorf("SaveMessage failed: %v", err)
		}
		if msg != nil && msg.Username != testutil.ValidTestUsername {
			t.Errorf("Expected username '%s', got '%s'", testutil.ValidTestUsername, msg.Username)
		}

		msgs, err := repo.GetMessages(ctx, aliceID, bobID, 10, 0)
		if err != nil {
			t.Errorf("GetMessages failed: %v", err)
		}
		if len(msgs) != 1 {
			t.Errorf("Expected 1 message, got %d", len(msgs))
		}
		if len(msgs) > 0 && msgs[0].Body != "Hello Bob" {
			t.Errorf("Expected body 'Hello Bob', got '%s'", msgs[0].Body)
		}
	})
}
