// Package models defines the core domain models and data structures
// used throughout the application including User, Post, Comment,
// Category, Session, and related types.
package models

//--------------------------------------------------------------------------------------|

type contextKey string

const (
	// UserKey is the context key for storing the UserIdentity in the request context.
	UserKey contextKey = "user"
)

//--------------------------------------------------------------------------------------|

// UserIdentity holds minimal information about an authenticated user for quick access in handlers.
type UserIdentity struct {
	ID       int    // User's ID
	Username string // User's unique username
	Role     string // User's system role (user, moderator, admin)
}

//--------------------------------------------------------------------------------------|

// GetIdentity extracts the UserIdentity from the provide context.
// If the context is empty or the identity is missing, it returns a guest identity (ID: 0, Role: "user").
func GetIdentity(ctx interface{ Value(any) any }) *UserIdentity {
	if ctx == nil {
		return &UserIdentity{ID: 0, Role: "user"}
	}
	if identity, ok := ctx.Value(UserKey).(*UserIdentity); ok {
		return identity
	}
	return &UserIdentity{ID: 0, Role: "user"}
}
