package testutil

import (
	"database/sql"
	"os"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

//--------------------------------------------------------------------------------------|

// SetupDB creates a test database with a custom schema.
// This is useful for testing error conditions or custom table structures.
// Note: This function does NOT return a cleanup function - caller must close the DB.
//
// Example usage:
//
//	db := SetupDB(t, testutil.UserSchema)
//	defer db.Close()
func SetupDB(t *testing.T, schema string) *sql.DB {
	t.Helper()

	db, err := sql.Open("sqlite3", ":memory:?_foreign_keys=on")
	if err != nil {
		t.Fatalf("Failed to open test database: %v", err)
	}

	if _, err := db.Exec(schema); err != nil {
		db.Close()
		t.Fatalf("Failed to create schema: %v", err)
	}

	return db
}

//--------------------------------------------------------------------------------------|

// SetupTestDB creates an in-memory SQLite database with the full schema.
// Returns the database and a cleanup function.
//
// Example usage:
//
//	db, cleanup := SetupTestDB(t)
//	defer cleanup()
func SetupTestDB(t *testing.T) (*sql.DB, func()) {
	t.Helper()

	db, err := sql.Open("sqlite3", ":memory:?_foreign_keys=on")
	if err != nil {
		t.Fatalf("Failed to open test database: %v", err)
	}

	// Load schema from file
	schema, err := os.ReadFile("../../schema.sql")
	if err != nil {
		// If schema file doesn't exist, use embedded schema
		schema = []byte(embeddedSchema)
	}

	if _, err := db.Exec(string(schema)); err != nil {
		db.Close()
		t.Fatalf("Failed to create schema: %v", err)
	}

	cleanup := func() {
		db.Close()
	}

	return db, cleanup
}

//--------------------------------------------------------------------------------------|

// SetupTestDBWithData creates a test database and populates it with common test data.
// Returns the database and a cleanup function.
func SetupTestDBWithData(t *testing.T) (*sql.DB, func()) {
	t.Helper()

	db, cleanup := SetupTestDB(t)

	// Insert test user
	_, err := db.Exec(`
		INSERT INTO users (id, email, username, password_hash, role, created_at)
		VALUES (?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
	`, TestUserID, ValidTestEmail, ValidTestUsername, "hashed_password", TestRoleUser)
	if err != nil {
		cleanup()
		t.Fatalf("Failed to insert test user: %v", err)
	}

	// Insert test user 2
	_, err = db.Exec(`
		INSERT INTO users (id, email, username, password_hash, role, created_at)
		VALUES (?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
	`, TestUserID2, "user2@example.com", "user2", "hashed_password", TestRoleUser)
	if err != nil {
		cleanup()
		t.Fatalf("Failed to insert test user 2: %v", err)
	}

	// Insert test admin
	_, err = db.Exec(`
		INSERT INTO users (id, email, username, password_hash, role, created_at)
		VALUES (?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
	`, TestAdminID, "admin@example.com", "admin", "hashed_password", TestRoleAdmin)
	if err != nil {
		cleanup()
		t.Fatalf("Failed to insert test admin: %v", err)
	}

	// Insert test categories
	db.Exec(`INSERT INTO categories (id, name) VALUES (?, ?)`, TestCategoryID, "General")
	db.Exec(`INSERT INTO categories (id, name) VALUES (?, ?)`, TestCategoryID+1, "Tech")

	// Insert test post
	_, err = db.Exec(`
		INSERT INTO posts (id, user_id, title, body, approved, approval_status)
		VALUES (?, ?, ?, ?, 1, 'approved')
	`, TestPostID, TestUserID, "Test Post", "Test Body")
	if err != nil {
		cleanup()
		t.Fatalf("Failed to insert test post: %v", err)
	}

	return db, cleanup
}

//--------------------------------------------------------------------------------------|

// UserSchema is the full database schema exported for testing purposes.
// Use this when you need to create a custom test database with SetupDB.
const UserSchema = embeddedSchema

// embeddedSchema is a fallback schema if schema.sql is not found
const embeddedSchema = `
CREATE TABLE IF NOT EXISTS users (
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

CREATE TABLE IF NOT EXISTS sessions (
	id TEXT PRIMARY KEY,
	user_id INTEGER NOT NULL,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	expires_at DATETIME NOT NULL,
	FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS categories (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS posts (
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

CREATE TABLE IF NOT EXISTS comments (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	post_id INTEGER NOT NULL,
	user_id INTEGER NOT NULL,
	parent_id INTEGER,
	body TEXT NOT NULL,
	depth INTEGER NOT NULL DEFAULT 0,
	approval_status TEXT NOT NULL DEFAULT 'pending',
	approved BOOLEAN NOT NULL DEFAULT 0,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
	FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
	FOREIGN KEY (parent_id) REFERENCES comments(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS post_categories (
	post_id INTEGER NOT NULL,
	category_id INTEGER NOT NULL,
	PRIMARY KEY (post_id, category_id),
	FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
	FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS likes (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL,
	target_type TEXT NOT NULL,
	target_id INTEGER NOT NULL,
	value INTEGER NOT NULL,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	UNIQUE(user_id, target_type, target_id)
);

CREATE TABLE IF NOT EXISTS notifications (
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

CREATE TABLE IF NOT EXISTS messages (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	sender_id INTEGER NOT NULL,
	receiver_id INTEGER NOT NULL,
	body TEXT NOT NULL,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY (sender_id) REFERENCES users(id) ON DELETE CASCADE,
	FOREIGN KEY (receiver_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS reports (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	reporter_id INTEGER NOT NULL,
	target_type TEXT NOT NULL,
	target_id INTEGER NOT NULL,
	reason TEXT NOT NULL,
	description TEXT,
	status TEXT NOT NULL DEFAULT 'pending',
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY (reporter_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS audit_logs (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER,
	username TEXT,
	action TEXT NOT NULL,
	target_type TEXT,
	target_id INTEGER,
	details TEXT,
	ip_address TEXT,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS moderator_requests (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER UNIQUE,
	status TEXT DEFAULT 'pending',
	requested_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE
);
`
