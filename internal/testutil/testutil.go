package testutil

import (
	"database/sql"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

//--------------------------------------------------------------------------------------|

const (
	UserSchema = `
	CREATE TABLE users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT NOT NULL UNIQUE,
		username TEXT NOT NULL UNIQUE,
		password_hash TEXT,
		age INTEGER,
		gender TEXT,
		first_name TEXT,
		last_name TEXT,
		google_id TEXT UNIQUE,
		github_id TEXT UNIQUE,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		role TEXT NOT NULL DEFAULT 'user'
	);
	CREATE UNIQUE INDEX idx_users_email_ci ON users(LOWER(email));
	CREATE UNIQUE INDEX idx_users_username_ci ON users(LOWER(username));
	`

	PostSchema = UserSchema + `
	CREATE TABLE posts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		title TEXT NOT NULL,
		body TEXT NOT NULL,
		image_url TEXT,
		approval_status TEXT NOT NULL DEFAULT 'pending',
		approved BOOLEAN NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);
	CREATE TABLE categories (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE
	);
	CREATE TABLE post_categories (
		post_id INTEGER NOT NULL,
		category_id INTEGER NOT NULL,
		PRIMARY KEY (post_id, category_id),
		FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
		FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE CASCADE
	);
	`

	FullSchema = PostSchema + `
	CREATE TABLE likes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		target_id INTEGER NOT NULL,
		target_type TEXT NOT NULL,
		value INTEGER NOT NULL,
		UNIQUE(user_id, target_id, target_type),
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);
	CREATE TABLE comments (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		post_id INTEGER NOT NULL,
		parent_id INTEGER,
		body TEXT NOT NULL,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		depth INTEGER NOT NULL DEFAULT 0,
		approval_status TEXT NOT NULL DEFAULT 'pending',
		approved BOOLEAN NOT NULL DEFAULT 0,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
		FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE
	);
	CREATE TABLE notifications (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		actor_id INTEGER NOT NULL,
		target_type TEXT NOT NULL,
		target_id INTEGER NOT NULL,
		notification_type TEXT NOT NULL,
		is_read BOOLEAN NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
		FOREIGN KEY (actor_id) REFERENCES users(id) ON DELETE CASCADE
	);
	CREATE TABLE moderator_requests (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL UNIQUE,
		status TEXT NOT NULL DEFAULT 'pending',
		requested_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		reviewed_by INTEGER,
		reviewed_at DATETIME,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);
	CREATE TABLE reports (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		reporter_id INTEGER NOT NULL,
		target_type TEXT NOT NULL,
		target_id INTEGER NOT NULL,
		reason TEXT NOT NULL,
		description TEXT,
		status TEXT NOT NULL DEFAULT 'pending',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		reviewed_by INTEGER,
		resolved_at DATETIME,
		FOREIGN KEY (reporter_id) REFERENCES users(id)
	);
	`
)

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

//--------------------------------------------------------------------------------------|

// SeedData inserts basic test data into the database
func SeedData(t *testing.T, db *sql.DB) {
	t.Helper()
	queries := []string{
		"INSERT INTO users (id, email, username, role) VALUES (1, 'user@example.com', 'user1', 'user')",
		"INSERT INTO users (id, email, username, role) VALUES (2, 'mod@example.com', 'mod1', 'moderator')",
		"INSERT INTO users (id, email, username, role) VALUES (3, 'admin@example.com', 'admin1', 'admin')",
		"INSERT INTO categories (id, name) VALUES (1, 'General'), (2, 'Tech')",
	}

	for _, q := range queries {
		if _, err := db.Exec(q); err != nil {
			t.Fatalf("Failed to seed data (%s): %v", q, err)
		}
	}
}
