// Package utils provides common helper functions and utilities used across the application,
// including caching, database transaction management, and environment variable handling.
package utils

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"forum/internal/testutil"
)

//--------------------------------------------------------------------------------------|

// TestWithTx ensures that the transaction helper correctly commits successful operations
// and rolls back changes when errors or panics occur.
func TestWithTx(t *testing.T) {
	db := testutil.SetupDB(t, `CREATE TABLE test (id INTEGER PRIMARY KEY, val TEXT)`)
	defer db.Close()

	t.Run("Success: Commit", func(t *testing.T) {
		err := WithTx(context.Background(), db, func(tx *sql.Tx) error {
			_, err := tx.Exec("INSERT INTO test (val) VALUES (?)", "success")
			return err
		})

		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		var val string
		err = db.QueryRow("SELECT val FROM test WHERE val = ?", "success").Scan(&val)
		if err != nil {
			t.Errorf("Failed to find inserted value: %v", err)
		}
	})

	t.Run("Error: Rollback", func(t *testing.T) {
		expectedErr := errors.New("fn error")
		err := WithTx(context.Background(), db, func(tx *sql.Tx) error {
			_, err := tx.Exec("INSERT INTO test (val) VALUES (?)", "should_rollback")
			if err != nil {
				return err
			}
			return expectedErr
		})

		if !errors.Is(err, expectedErr) {
			t.Errorf("Expected error %v, got %v", expectedErr, err)
		}

		var count int
		db.QueryRow("SELECT COUNT(*) FROM test WHERE val = ?", "should_rollback").Scan(&count)
		if count != 0 {
			t.Errorf("Expected 0 rows found, got %d", count)
		}
	})

	t.Run("Panic: Rollback", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Error("Expected panic, got nil")
			}
			var count int
			db.QueryRow("SELECT COUNT(*) FROM test WHERE val = ?", "panic_rollback").Scan(&count)
			if count != 0 {
				t.Errorf("Expected 0 rows found after panic, got %d", count)
			}
		}()

		_ = WithTx(context.Background(), db, func(tx *sql.Tx) error {
			tx.Exec("INSERT INTO test (val) VALUES (?)", "panic_rollback")
			panic("something went wrong")
		})
	})
}
