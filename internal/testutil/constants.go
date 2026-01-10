// Package testutil provides helper functions and data for testing the forum application,
// including database setup, mocks, and common constants.
package testutil

import "time"

//--------------------------------------------------------------------------------------|

// Test data constants - use these instead of hardcoded values in tests.
const (
	// Valid test credentials
	ValidTestEmail    = "test@example.com"
	ValidTestPassword = "Password123!"
	ValidTestUsername = "testuser"

	// Invalid test credentials
	InvalidTestEmail    = "invalid-email"
	InvalidTestPassword = "short"
	InvalidTestUsername = "u"

	// Size limits (should match production limits)
	MaxCommentBodyLength = 5000
	MaxPostTitleLength   = 200
	MaxPostBodyLength    = 10000
	MinUsernameLength    = 3
	MinPasswordLength    = 8

	// Test timeouts
	DefaultTestTimeout = 1 * time.Second
	QuickTestTimeout   = 100 * time.Millisecond
	LongTestTimeout    = 5 * time.Second

	// Test IDs - use these for consistency
	TestUserID        = 1
	TestUserID2       = 2
	TestAdminID       = 100
	TestPostID        = 1
	TestCommentID     = 1
	TestCategoryID    = 1
	TestCategoryName  = "General"
	TestCategoryName2 = "Tech"

	// Test roles
	TestRoleUser      = "user"
	TestRoleModerator = "moderator"
	TestRoleAdmin     = "admin"

	// HTTP test values
	TestRemoteAddr = "1.2.3.4:1234"
	TestUserAgent  = "test-agent/1.0"
)

//--------------------------------------------------------------------------------------|

// Common test data structures used to simplify request building in tests.
var (
	// ValidRegisterRequest is a valid registration request for testing
	ValidRegisterRequest = map[string]interface{}{
		"email":      ValidTestEmail,
		"username":   ValidTestUsername,
		"password":   ValidTestPassword,
		"age":        20,
		"gender":     "male",
		"first_name": "Test",
		"last_name":  "User",
	}

	// ValidLoginRequest is a valid login request for testing
	ValidLoginRequest = map[string]interface{}{
		"email":    ValidTestEmail,
		"password": ValidTestPassword,
	}

	// ValidPostRequest is a valid post creation request for testing
	ValidPostRequest = map[string]interface{}{
		"title":        "Test Post Title",
		"body":         "This is a test post body with enough content.",
		"category_ids": []int{TestCategoryID},
	}

	// ValidCommentRequest is a valid comment creation request for testing
	ValidCommentRequest = map[string]interface{}{
		"post_id": TestPostID,
		"body":    "This is a test comment.",
	}
)
