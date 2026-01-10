// Package models defines the core domain models and data structures
// used throughout the application including User, Post, Comment,
// Category, Session, and related types.
package models

import (
	"errors"
	"fmt"
)

//--------------------------------------------------------------------------------------|

// Structured Error Types
// These types provide more context than simple sentinel errors.

// ValidationError represents a failed input validation.
type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	if e.Field != "" {
		return fmt.Sprintf("validation error on field '%s': %s", e.Field, e.Message)
	}
	return e.Message
}

// DatabaseError wraps errors occurring during database operations.
type DatabaseError struct {
	Operation string // The operation being performed: "insert", "update", "delete", "query"
	Table     string // The table involved in the operation.
	Err       error  // The underlying error returned by the database driver.
}

func (e DatabaseError) Error() string {
	return fmt.Sprintf("database error during %s on %s: %v", e.Operation, e.Table, e.Err)
}

func (e DatabaseError) Unwrap() error {
	return e.Err
}

// AuthorizationError represents a failure to authorize a user for an action.
type AuthorizationError struct {
	UserID   int    // The ID of the user who failed authorization.
	Resource string // The resource the user attempted to access.
	Action   string // The action the user attempted to perform.
}

func (e AuthorizationError) Error() string {
	if e.UserID > 0 {
		return fmt.Sprintf("user %d not authorized to %s %s", e.UserID, e.Action, e.Resource)
	}
	return fmt.Sprintf("unauthorized request to %s %s", e.Action, e.Resource)
}

// NotFoundError indicates that a requested resource does not exist.
type NotFoundError struct {
	Resource string // The name of the resource (e.g., "Post", "User").
	ID       any    // The identifier of the missing resource.
}

func (e NotFoundError) Error() string {
	return fmt.Sprintf("%s with ID %v not found", e.Resource, e.ID)
}

//--------------------------------------------------------------------------------------|

var (
	ErrSessionNotFound       = errors.New("session not found")
	ErrPostNotFound          = errors.New("post not found")
	ErrCommentNotFound       = errors.New("comment not found")
	ErrParentCommentNotFound = errors.New("parent comment not found")
	ErrUserNotFound          = errors.New("user not found")
	ErrUniqueConstraint      = errors.New("unique constraint violation")
	ErrForeignKeyConstraint  = errors.New("foreign key constraint violation")

	// Validation Errors
	ErrCommentDepthExceeded = errors.New("comment depth limit exceeded")
	ErrInvalidCredentials   = errors.New("invalid email or password")
	ErrInvalidEmail         = errors.New("email must be a valid format and less than 255 characters")
	ErrUserAlreadyExists    = errors.New("email or username already exists")
	ErrUsernameLength       = errors.New("username must be between 3 and 16 characters")
	ErrUsernameFormat       = errors.New("username can only contain letters, numbers, hyphens, and underscores")
	ErrPasswordLength       = errors.New("password must be between 8 and 128 characters")
	ErrPasswordComplexity   = errors.New("password must contain at least one uppercase, one lowercase, one number, and one symbol")
	ErrInvalidCategoryName  = errors.New("category name must be 1-50 characters")
	ErrInvalidPostTitle     = errors.New("post title must be 1-200 characters")
	ErrInvalidPostBody      = errors.New("post body must be 1-3000 characters")
	ErrInvalidCommentBody   = errors.New("comment body must be 1-1250 characters")
	ErrImageTooBig          = errors.New("image is too big")
	ErrInvalidImageFormat   = errors.New("invalid image format")
)
