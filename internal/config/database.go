// Package config provides application configuration management,
// dependency injection, database initialization, and route setup.
package config

import (
	"database/sql"
	"fmt"
	"os"
	"strings"
)

//--------------------------------------------------------------------------------------|

// Migrate applies database schema changes and initializes the database.
func Migrate(db *sql.DB, schemaPath string) error {
	schema, err := os.ReadFile(schemaPath)
	if err != nil {
		return err
	}

	if _, err = db.Exec(string(schema)); err != nil {
		return err
	}

	if err := addColumn(db, "users", "google_id", "TEXT"); err != nil {
		return err
	}
	if err := addColumn(db, "users", "github_id", "TEXT"); err != nil {
		return err
	}
	if err := addColumn(db, "users", "age", "INTEGER"); err != nil {
		return err
	}
	if err := addColumn(db, "users", "gender", "TEXT"); err != nil {
		return err
	}
	if err := addColumn(db, "users", "first_name", "TEXT"); err != nil {
		return err
	}
	if err := addColumn(db, "users", "last_name", "TEXT"); err != nil {
		return err
	}
	if err := addColumn(db, "posts", "image_url", "TEXT"); err != nil {
		return err
	}
	if err := addColumn(db, "posts", "approval_status", "TEXT", "pending"); err != nil {
		return err
	}
	if err := addColumn(db, "posts", "approved", "INTEGER", "0"); err != nil {
		return err
	}
	if err := addColumn(db, "comments", "approval_status", "TEXT", "pending"); err != nil {
		return err
	}
	if err := addColumn(db, "comments", "approved", "INTEGER", "0"); err != nil {
		return err
	}

	_, err = db.Exec("CREATE UNIQUE INDEX IF NOT EXISTS idx_moderator_requests_user_id ON moderator_requests(user_id)")
	if err != nil {
		return fmt.Errorf("creating unique index: %v", err)
	}

	return nil
}

//--------------------------------------------------------------------------------------|

func addColumn(db *sql.DB, table, column, colType string, defaultValue ...string) error {
	query := fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", table, column, colType)
	if len(defaultValue) > 0 {
		query = fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s NOT NULL DEFAULT '%s'", table, column, colType, defaultValue[0])
	}
	_, err := db.Exec(query)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate column name") {
			return nil
		}
		return fmt.Errorf("adding %s to %s: %v", column, table, err)
	}

	return nil
}
