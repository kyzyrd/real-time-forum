// Package notifications provides user notification functionality
// for likes, dislikes, and comments on user content.
package notifications

import (
	"context"
	"database/sql"
	"fmt"
	"forum/internal/models"
)

//--------------------------------------------------------------------------------------|

// Repository defines the interface for notification-related data operations.
type Repository interface {
	// CreateNotification creates a new notification in the database.
	CreateNotification(ctx context.Context, userID, actorID int, targetType string, targetID int, notificationType string) error
	// GetUserNotifications retrieves a paginated list of notifications for a specific user.
	GetUserNotifications(ctx context.Context, userID, limit, offset int) ([]models.Notification, error)
	// GetUnreadCount returns the number of unread notifications for a specific user.
	GetUnreadCount(ctx context.Context, userID int) (int, error)
	// MarkAsRead marks a single notification as read.
	MarkAsRead(ctx context.Context, notificationID, userID int) error
	// MarkAllAsRead marks all unread notifications for a user as read.
	MarkAllAsRead(ctx context.Context, userID int) error
}

//--------------------------------------------------------------------------------------|

type sqlRepository struct {
	db *sql.DB
}

// NewRepository creates a new instance of the notifications repository.
func NewRepository(db *sql.DB) Repository {
	return &sqlRepository{db: db}
}

//--------------------------------------------------------------------------------------|

func (r *sqlRepository) CreateNotification(ctx context.Context, userID, actorID int, targetType string, targetID int, notificationType string) error {
	if userID == actorID {
		return nil
	}

	_, err := r.db.ExecContext(ctx,
		`INSERT INTO notifications (user_id, actor_id, target_type, target_id, notification_type)
		 VALUES (?, ?, ?, ?, ?)`,
		userID, actorID, targetType, targetID, notificationType)
	return err
}

//--------------------------------------------------------------------------------------|

func (r *sqlRepository) GetUserNotifications(ctx context.Context, userID, limit, offset int) ([]models.Notification, error) {
	query := `
		SELECT 
			n.id, n.user_id, n.actor_id, u.username as actor_username,
			n.target_type, n.target_id,
			COALESCE(CASE 
				WHEN n.target_type = 'post' THEN p.title
				WHEN n.target_type = 'comment' THEN (SELECT p2.title FROM posts p2 JOIN comments c ON c.post_id = p2.id WHERE c.id = n.target_id)
				ELSE ''
			END, 'Deleted post/comment') as target_title,
			COALESCE(CASE 
				WHEN n.target_type = 'post' THEN n.target_id
				WHEN n.target_type = 'comment' THEN (SELECT post_id FROM comments WHERE id = n.target_id)
				ELSE 0
			END, 0) as link_id,
			n.notification_type, n.is_read, n.created_at
		FROM notifications n
		JOIN users u ON n.actor_id = u.id
		LEFT JOIN posts p ON n.target_type = 'post' AND n.target_id = p.id
		WHERE n.user_id = ?
		ORDER BY n.created_at DESC
		LIMIT ? OFFSET ?`

	rows, err := r.db.QueryContext(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	notifications := []models.Notification{}
	for rows.Next() {
		var n models.Notification
		if err := rows.Scan(&n.ID, &n.UserID, &n.ActorID, &n.ActorUsername,
			&n.TargetType, &n.TargetID, &n.TargetTitle, &n.LinkID,
			&n.NotificationType, &n.IsRead, &n.CreatedAt); err != nil {
			return nil, err
		}
		notifications = append(notifications, n)
	}
	return notifications, nil
}

//--------------------------------------------------------------------------------------|

func (r *sqlRepository) GetUnreadCount(ctx context.Context, userID int) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM notifications WHERE user_id = ? AND is_read = 0`,
		userID).Scan(&count)
	return count, err
}

//--------------------------------------------------------------------------------------|

func (r *sqlRepository) MarkAsRead(ctx context.Context, notificationID, userID int) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE notifications SET is_read = 1 WHERE id = ? AND user_id = ?`,
		notificationID, userID)
	if err != nil {
		return fmt.Errorf("mark notification as read failed: %w", err)
	}
	return nil
}

//--------------------------------------------------------------------------------------|

func (r *sqlRepository) MarkAllAsRead(ctx context.Context, userID int) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE notifications SET is_read = 1 WHERE user_id = ? AND is_read = 0`,
		userID)
	if err != nil {
		return fmt.Errorf("mark all as read failed: %w", err)
	}
	return nil
}
