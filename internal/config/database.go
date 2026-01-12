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

	type colDef struct {
		table      string
		column     string
		colType    string
		defaultVal []string
	}

	columns := []colDef{
		{"users", "google_id", "TEXT", nil},
		{"users", "github_id", "TEXT", nil},
		{"users", "age", "INTEGER", nil},
		{"users", "gender", "TEXT", nil},
		{"users", "first_name", "TEXT", nil},
		{"users", "last_name", "TEXT", nil},
		{"posts", "image_url", "TEXT", nil},
		{"messages", "image_url", "TEXT", nil},
		{"posts", "approval_status", "TEXT", []string{"pending"}},
		{"posts", "approved", "INTEGER", []string{"0"}},
		{"comments", "approval_status", "TEXT", []string{"pending"}},
		{"comments", "approved", "INTEGER", []string{"0"}},
	}

	for _, col := range columns {
		if err := addColumn(db, col.table, col.column, col.colType, col.defaultVal...); err != nil {
			return err
		}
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
