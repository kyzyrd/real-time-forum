// Package models defines the core domain models and data structures
// used throughout the application including User, Post, Comment,
// Category, Session, and related types.
package models

import (
	"time"
)

//--------------------------------------------------------------------------------------|

const (
	// MaxCommentDepth limits the nesting level of comment replies to prevent UI breakage
	// and excessive database recursion. Value 9 means up to 10 levels deep (0-9).
	MaxCommentDepth = 9

	// Role constants for user authorization.
	RoleUser      = "user"
	RoleModerator = "moderator"
	RoleAdmin     = "admin"

	// Status constants for content approval.
	StatusPending  = "pending"
	StatusApproved = "approved"
	StatusRejected = "rejected"

	// ReportReason constants for categorization of moderation reports.
	ReportReasonIrrelevant = "irrelevant"
	ReportReasonObscene    = "obscene"
	ReportReasonIllegal    = "illegal"
	ReportReasonInsulting  = "insulting"

	// ReportStatus constants for reporting workflow.
	ReportStatusPending   = "pending"
	ReportStatusResolved  = "resolved"
	ReportStatusDismissed = "dismissed"

	// Target constants for moderation targets.
	TargetPost    = "post"
	TargetComment = "comment"

	// NotificationType constants for different user notifications.
	NotificationTypeLike    = "like"
	NotificationTypeDislike = "dislike"
	NotificationTypeComment = "comment"
)

//--------------------------------------------------------------------------------------|

// User represents a registered user in the system.
type User struct {
	ID           int       `db:"id" json:"id"`
	Username     string    `db:"username" json:"username"`
	Email        string    `db:"email" json:"email"`
	PasswordHash *string   `db:"password_hash" json:"-"`
	Age          int       `db:"age" json:"age"`
	Gender       string    `db:"gender" json:"gender"`
	FirstName    string    `db:"first_name" json:"first_name"`
	LastName     string    `db:"last_name" json:"last_name"`
	GoogleID     *string   `db:"google_id" json:"google_id,omitempty"`
	GithubID     *string   `db:"github_id" json:"github_id,omitempty"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
	Role         string    `db:"role" json:"role"`
}

//--------------------------------------------------------------------------------------|

// UpdateProfileRequest defines the payload for profile updates.
type UpdateProfileRequest struct {
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Age       int    `json:"age"`
	Gender    string `json:"gender"`
	Password  string `json:"password,omitempty"`
}

// RegisterRequest defines the payload for user registration.
type RegisterRequest struct {
	Email     string `json:"email"`
	Username  string `json:"username"`
	Password  string `json:"password"`
	Age       int    `json:"age"`
	Gender    string `json:"gender"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

// LoginRequest defines the payload for user authentication.
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

//--------------------------------------------------------------------------------------|

// Message represents a chat message between users.
type Message struct {
	ID         int       `db:"id" json:"id"`
	SenderID   int       `db:"sender_id" json:"sender_id"`
	ReceiverID int       `db:"receiver_id" json:"receiver_id"`
	Username   string    `json:"username"` // Sender's username
	Body       string    `db:"body" json:"body"`
	ImageURL   *string   `db:"image_url" json:"image_url,omitempty"`
	CreatedAt  time.Time `db:"created_at" json:"created_at"`
}

//--------------------------------------------------------------------------------------|

// Post represents a user-created forum post.
type Post struct {
	ID             int        `db:"id" json:"id"`
	UserID         int        `db:"user_id" json:"user_id"`
	Username       string     `db:"username" json:"username"`
	Title          string     `db:"title" json:"title"`
	Body           string     `db:"body" json:"body"`
	ImageURL       *string    `db:"image_url" json:"image_url,omitempty"`
	CreatedAt      time.Time  `db:"created_at" json:"created_at"`
	Likes          int        `db:"likes" json:"likes"`
	Dislikes       int        `db:"dislikes" json:"dislikes"`
	UserLike       *int       `db:"user_like" json:"user_like,omitempty"`
	ApprovalStatus string     `db:"approval_status" json:"approval_status"`
	Approved       bool       `db:"approved" json:"approved"`
	Categories     []Category `json:"categories"`
}

//--------------------------------------------------------------------------------------|

// Comment represents a user comment on a post or another comment.
type Comment struct {
	ID             int        `db:"id" json:"id"`
	PostID         int        `db:"post_id" json:"post_id"`
	UserID         int        `db:"user_id" json:"user_id"`
	ViewerID       int        `db:"viewer_id" json:"viewer_id"`
	Username       string     `db:"username" json:"username"`
	ParentID       *int       `db:"parent_id" json:"parent_id,omitempty"`
	Body           string     `db:"body" json:"body"`
	CreatedAt      time.Time  `db:"created_at" json:"created_at"`
	Likes          int        `db:"likes" json:"likes"`
	Dislikes       int        `db:"dislikes" json:"dislikes"`
	UserLike       *int       `db:"user_like" json:"user_like,omitempty"`
	Depth          int        `json:"depth"`
	ApprovalStatus string     `db:"approval_status" json:"approval_status"`
	Approved       bool       `db:"approved" json:"approved"`
	MaxDepth       int        `json:"max_depth"`
	Children       []*Comment `json:"replies"`
}

//--------------------------------------------------------------------------------------|

// Category represents a post category.
type Category struct {
	ID   int    `db:"id" json:"id"`
	Name string `db:"name" json:"name"`
}

//--------------------------------------------------------------------------------------|

// Session represents a user's web session.
type Session struct {
	ID        string    `db:"id" json:"id"`
	UserID    int       `db:"user_id" json:"user_id"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
	ExpiresAt time.Time `db:"expires_at" json:"expires_at"`
}

//--------------------------------------------------------------------------------------|

// ModeratorRequest represents a user request to become a moderator.
type ModeratorRequest struct {
	ID          int        `db:"id" json:"id"`
	UserID      int        `db:"user_id" json:"user_id"`
	Username    string     `db:"username" json:"username"`
	Status      string     `db:"status" json:"status"`
	RequestedAt time.Time  `db:"requested_at" json:"requested_at"`
	ReviewedBy  *int       `db:"reviewed_by" json:"reviewed_by,omitempty"`
	ReviewedAt  *time.Time `db:"reviewed_at" json:"reviewed_at,omitempty"`
}

//--------------------------------------------------------------------------------------|

// Report represents a moderation report for a post or comment.
type Report struct {
	ID            int        `db:"id" json:"id"`
	ReporterID    int        `db:"reporter_id" json:"reporter_id"`
	ReporterName  string     `db:"reporter_name" json:"reporter_name"`
	TargetType    string     `db:"target_type" json:"target_type"`
	TargetID      int        `db:"target_id" json:"target_id"`
	Reason        string     `db:"reason" json:"reason"`
	Description   string     `db:"description" json:"description"`
	Status        string     `db:"status" json:"status"`
	CreatedAt     time.Time  `db:"created_at" json:"created_at"`
	ReviewedBy    *int       `db:"reviewed_by" json:"reviewed_by,omitempty"`
	AdminResponse *string    `db:"admin_response" json:"admin_response,omitempty"`
	ResolvedAt    *time.Time `db:"resolved_at" json:"resolved_at,omitempty"`
}

//--------------------------------------------------------------------------------------|

// Notification represents a system notification for a user.
type Notification struct {
	ID               int       `db:"id" json:"id"`
	UserID           int       `db:"user_id" json:"user_id"`
	ActorID          int       `db:"actor_id" json:"actor_id"`
	ActorUsername    string    `db:"actor_username" json:"actor_username"`
	TargetType       string    `db:"target_type" json:"target_type"`
	TargetID         int       `db:"target_id" json:"target_id"`
	TargetTitle      string    `db:"target_title" json:"target_title"`
	LinkID           int       `db:"link_id" json:"link_id"`
	NotificationType string    `db:"notification_type" json:"notification_type"`
	IsRead           bool      `db:"is_read" json:"is_read"`
	CreatedAt        time.Time `db:"created_at" json:"created_at"`
}

//--------------------------------------------------------------------------------------|

// AuditLog represents an entry in the system's audit trail.
type AuditLog struct {
	ID         int       `db:"id" json:"id"`
	UserID     *int      `db:"user_id" json:"user_id,omitempty"`
	Action     string    `db:"action" json:"action"`
	TargetType *string   `db:"target_type" json:"target_type,omitempty"`
	TargetID   *int      `db:"target_id" json:"target_id,omitempty"`
	Details    *string   `db:"details" json:"details,omitempty"`
	IPAddress  *string   `db:"ip_address" json:"ip_address,omitempty"`
	CreatedAt  time.Time `db:"created_at" json:"created_at"`
}
