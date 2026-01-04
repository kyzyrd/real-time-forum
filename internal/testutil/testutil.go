package testutil

import (
	"database/sql"
	"forum/internal/web"
	"os"
	"path/filepath"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

//--------------------------------------------------------------------------------------|

// SetupTemplates creates a temporary directory with mock templates for testing
func SetupTemplates(t *testing.T) (string, *web.TemplateStore) {
	tempDir, err := os.MkdirTemp("", "templates_test_*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}

	legacyDir := filepath.Join(tempDir, "legacy")
	if err := os.MkdirAll(legacyDir, 0755); err != nil {
		t.Fatalf("Failed to create legacy dir: %v", err)
	}

	// Files expected in legacy/
	legacyFiles := []string{
		"post.html", "posts.html", "login.html", "register.html",
		"categories.html", "like_dislike.html", "comments.html",
	}
	// Files expected in root/
	rootFiles := []string{
		"layout.html", "create_post.html", "edit_post.html", "category_create.html",
		"admin_dashboard.html", "moderator_request.html", "notifications.html", "error.html",
	}

	content := `{{define "layout"}}{{.}}{{template "content" .}}{{end}}{{define "content"}}{{end}}{{define "like_dislike"}}{{end}}{{define "comments"}}{{end}}`

	for _, f := range legacyFiles {
		err = os.WriteFile(filepath.Join(legacyDir, f), []byte(content), 0644)
		if err != nil {
			t.Fatalf("Failed to write legacy/%s: %v", f, err)
		}
	}
	for _, f := range rootFiles {
		err = os.WriteFile(filepath.Join(tempDir, f), []byte(content), 0644)
		if err != nil {
			t.Fatalf("Failed to write %s: %v", f, err)
		}
	}

	ts, err := web.NewTemplateStore(tempDir)
	if err != nil {
		t.Fatalf("Failed to create TemplateStore: %v", err)
	}
	return tempDir, ts
}

//--------------------------------------------------------------------------------------|

// SetupDB initializes an in-memory SQLite database with a base schema
func SetupDB(t *testing.T, schema string) *sql.DB {
	t.Helper()

	db, err := sql.Open("sqlite3", ":memory:?_foreign_keys=on")
	if err != nil {
		t.Fatalf("Failed to open in-memory db: %v", err)
	}
	db.SetMaxOpenConns(1)

	if schema != "" {
		if _, err := db.Exec(schema); err != nil {
			db.Close()
			t.Fatalf("Failed to execute schema: %v", err)
		}
	}

	return db
}
