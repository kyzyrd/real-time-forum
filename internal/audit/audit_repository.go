// Package audit provides functionality for logging and retrieving administrative
// and user actions for accountability and security tracking.
package audit

import (
	"context"
	"database/sql"
	"fmt"
	"forum/internal/models"
)

//--------------------------------------------------------------------------------------|

// Repository defines the interface for persisting and retrieving audit log entries.
type Repository interface {
	// Log records a new audit event.
	Log(ctx context.Context, entry *models.AuditLog) error
	// GetLogs retrieves a paginated list of audit logs.
	GetLogs(ctx context.Context, limit, offset int) ([]models.AuditLog, error)
}

//--------------------------------------------------------------------------------------|

type sqlRepository struct {
	db *sql.DB
}

// NewRepository creates a new instance of the audit repository.
func NewRepository(db *sql.DB) Repository {
	return &sqlRepository{db: db}
}

//--------------------------------------------------------------------------------------|

// Log records a new audit event.
func (r *sqlRepository) Log(ctx context.Context, entry *models.AuditLog) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO audit_logs (user_id, action, target_type, target_id, details, ip_address)
		VALUES (?, ?, ?, ?, ?, ?)`,
		entry.UserID, entry.Action, entry.TargetType, entry.TargetID, entry.Details, entry.IPAddress)
	if err != nil {
		return fmt.Errorf("failed to save audit log: %w", err)
	}
	return nil
}

//--------------------------------------------------------------------------------------|

// GetLogs retrieves a paginated list of audit logs.
func (r *sqlRepository) GetLogs(ctx context.Context, limit, offset int) ([]models.AuditLog, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_id, action, target_type, target_id, details, ip_address, created_at
		FROM audit_logs
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?`, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query audit logs: %w", err)
	}
	defer rows.Close()

	var logs []models.AuditLog
	for rows.Next() {
		var l models.AuditLog
		err := rows.Scan(&l.ID, &l.UserID, &l.Action, &l.TargetType, &l.TargetID, &l.Details, &l.IPAddress, &l.CreatedAt)
		if err != nil {
			return nil, err
		}
		logs = append(logs, l)
	}
	return logs, nil
}
