// Package comments provides functionality for creating, managing,
// and moderating user comments with support for nested replies
// and depth limitations.
package comments

import (
	"context"
	"database/sql"
	"fmt"
	"forum/internal/models"
	"log"
	"strings"
)

//--------------------------------------------------------------------------------------|

// Repository defines the interface for persisting and retrieving comment data.
type Repository interface {
	// CreateComment adds a new comment to a post, managing nesting and approval status.
	CreateComment(ctx context.Context, userID, postID int, isPrivileged bool, body string, parentID *int) error
	// DeleteComment removes a comment by ID and returns the associated post ID.
	DeleteComment(ctx context.Context, commentID int) (int, error)
	// GetComment retrieves a specific comment by ID.
	GetComment(ctx context.Context, commentID int) (*models.Comment, error)
	// GetPendingComments lists all comments awaiting moderation.
	GetPendingComments(ctx context.Context) ([]models.Comment, error)
	// ApproveComment approves a pending comment, making it visible.
	ApproveComment(ctx context.Context, commentID int) error
	// RejectComment rejects a pending comment.
	RejectComment(ctx context.Context, commentID int) error
}

//--------------------------------------------------------------------------------------|

type sqlRepository struct {
	db *sql.DB
}

// NewRepository creates a new instance of the comment repository.
func NewRepository(db *sql.DB) Repository {
	return &sqlRepository{db: db}
}

//--------------------------------------------------------------------------------------|

// CreateComment persists a new comment, checking for parent existence and depth limits.
func (r *sqlRepository) CreateComment(ctx context.Context, userID, postID int, isPrivileged bool, body string, parentID *int) error {
	var depth int
	if parentID != nil {
		err := r.db.QueryRowContext(ctx, `SELECT depth FROM comments WHERE id = ?`, *parentID).Scan(&depth)

		if err == sql.ErrNoRows {
			return models.ErrParentCommentNotFound
		}
		if err != nil {
			log.Printf("Error checking parent comment depth: %v", err)
			return fmt.Errorf("database query error: %w", err)
		}
		if depth >= models.MaxCommentDepth {
			return models.ErrCommentDepthExceeded
		}
		depth++
	}

	approvalStatus := models.StatusPending
	approved := 0
	if isPrivileged {
		approvalStatus = models.StatusApproved
		approved = 1
	}

	var sqlParentID sql.NullInt64
	if parentID != nil {
		sqlParentID = sql.NullInt64{Int64: int64(*parentID), Valid: true}
	}

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO comments (user_id, post_id, parent_id, body, depth, approval_status, approved)
		VALUES (?, ?, ?, ?, ?, ?, ?)`, userID, postID, sqlParentID, body, depth, approvalStatus, approved)
	if err != nil {
		if strings.Contains(err.Error(), "FOREIGN KEY constraint failed") {
			return models.ErrForeignKeyConstraint
		}
		return fmt.Errorf("create comment failed: %w", err)
	}
	return nil
}

//--------------------------------------------------------------------------------------|

// DeleteComment removes a comment from the database by its ID.
func (r *sqlRepository) DeleteComment(ctx context.Context, commentID int) (int, error) {
	var postID int
	err := r.db.QueryRowContext(ctx, `SELECT post_id FROM comments WHERE id = ?`, commentID).Scan(&postID)
	if err == sql.ErrNoRows {
		return 0, models.ErrCommentNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("database query error: %w", err)
	}

	_, err = r.db.ExecContext(ctx, `DELETE FROM comments WHERE id = ?`, commentID)
	if err != nil {
		return 0, fmt.Errorf("delete comment failed: %w", err)
	}
	return postID, nil
}

//--------------------------------------------------------------------------------------|

// GetComment retrieves a single comment by its unique ID.
func (r *sqlRepository) GetComment(ctx context.Context, commentID int) (*models.Comment, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, user_id, post_id, parent_id, body, depth, approval_status, approved, created_at 
		FROM comments WHERE id = ?`, commentID)
	return r.scanComment(row)
}

//--------------------------------------------------------------------------------------|

func (r *sqlRepository) scanComments(rows *sql.Rows) ([]models.Comment, error) {
	var comments []models.Comment
	for rows.Next() {
		c, err := r.scanComment(rows)
		if err != nil {
			return nil, err
		}
		comments = append(comments, *c)
	}
	return comments, nil
}

//--------------------------------------------------------------------------------------|

func (r *sqlRepository) scanComment(scanner interface {
	Scan(dest ...any) error
}) (*models.Comment, error) {
	var c models.Comment
	var parentID sql.NullInt64
	err := scanner.Scan(
		&c.ID, &c.UserID, &c.PostID, &parentID, &c.Body, &c.Depth, &c.ApprovalStatus, &c.Approved, &c.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, models.ErrCommentNotFound
		}
		return nil, err
	}

	if parentID.Valid {
		pID := int(parentID.Int64)
		c.ParentID = &pID
	}
	return &c, nil
}

//--------------------------------------------------------------------------------------|

// GetPendingComments retrieves all comments currently awaiting moderation.
func (r *sqlRepository) GetPendingComments(ctx context.Context) ([]models.Comment, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT c.id, c.user_id, c.post_id, c.parent_id, c.body, c.depth, c.approval_status, c.approved, c.created_at
		FROM comments c
		WHERE c.approval_status = ?
		ORDER BY c.created_at ASC`, models.StatusPending)
	if err != nil {
		return nil, fmt.Errorf("get pending comments failed: %w", err)
	}
	defer rows.Close()

	return r.scanComments(rows)
}

//--------------------------------------------------------------------------------------|

// ApproveComment marks a comment as approved and visible.
func (r *sqlRepository) ApproveComment(ctx context.Context, commentID int) error {
	_, err := r.db.ExecContext(ctx, `UPDATE comments SET approval_status = ?, approved = 1 WHERE id = ?`, models.StatusApproved, commentID)
	if err != nil {
		return fmt.Errorf("approve comment failed: %w", err)
	}
	return nil
}

//--------------------------------------------------------------------------------------|

// RejectComment marks a comment as rejected.
func (r *sqlRepository) RejectComment(ctx context.Context, commentID int) error {
	_, err := r.db.ExecContext(ctx, `UPDATE comments SET approval_status = ?, approved = 0 WHERE id = ?`, models.StatusRejected, commentID)
	if err != nil {
		return fmt.Errorf("reject comment failed: %w", err)
	}
	return nil
}
