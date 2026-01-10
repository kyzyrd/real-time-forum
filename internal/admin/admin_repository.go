// Package admin provides administrative functionality for managing
// the forum including content moderation, user role management,
// and handling moderator requests.
package admin

import (
	"context"
	"database/sql"
	"fmt"
	"forum/internal/models"
)

//--------------------------------------------------------------------------------------|

// Repository defines the interface for persisting and retrieving administrative data.
type Repository interface {
	// GetPendingModRequests fetches all pending requests for moderator status.
	GetPendingModRequests(ctx context.Context) ([]models.ModeratorRequest, error)
	// GetPendingReports retrieves all unresolved content reports.
	GetPendingReports(ctx context.Context) ([]models.Report, error)
	// UpdateUserRole changes the role of a specified user (e.g., to moderator or admin).
	UpdateUserRole(ctx context.Context, userID int, role string) error
	// ResolveModRequest updates the status of a moderator promotion request.
	ResolveModRequest(ctx context.Context, userID int, status string) error
	// ResolveReport updates the status of a content report.
	ResolveReport(ctx context.Context, reportID int, status string) error
}

//--------------------------------------------------------------------------------------|

type sqlRepository struct {
	db *sql.DB
}

// NewRepository creates a new instance of the admin repository.
func NewRepository(db *sql.DB) Repository {
	return &sqlRepository{db: db}
}

//--------------------------------------------------------------------------------------|

// GetPendingModRequests fetches all pending requests for moderator status.
func (r *sqlRepository) GetPendingModRequests(ctx context.Context) ([]models.ModeratorRequest, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT mr.id, mr.user_id, u.username, mr.status, mr.requested_at
		FROM moderator_requests mr
		JOIN users u ON u.id = mr.user_id
		WHERE mr.status = ?
		ORDER BY mr.requested_at ASC`, models.StatusPending)
	if err != nil {
		return nil, fmt.Errorf("get pending mod requests failed: %w", err)
	}
	defer rows.Close()

	var requests []models.ModeratorRequest
	for rows.Next() {
		var mr models.ModeratorRequest
		if err := rows.Scan(&mr.ID, &mr.UserID, &mr.Username, &mr.Status, &mr.RequestedAt); err != nil {
			return nil, err
		}
		requests = append(requests, mr)
	}
	return requests, nil
}

//--------------------------------------------------------------------------------------|

// GetPendingReports retrieves all unresolved content reports.
func (r *sqlRepository) GetPendingReports(ctx context.Context) ([]models.Report, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT re.id, re.reporter_id, u.username, re.target_type, re.target_id, re.reason, re.description, re.status, re.created_at
		FROM reports re
		JOIN users u ON u.id = re.reporter_id
		WHERE re.status = ?
		ORDER BY re.created_at ASC`, models.ReportStatusPending)
	if err != nil {
		return nil, fmt.Errorf("get pending reports failed: %w", err)
	}
	defer rows.Close()

	var reports []models.Report
	for rows.Next() {
		var re models.Report
		if err := rows.Scan(&re.ID, &re.ReporterID, &re.ReporterName, &re.TargetType, &re.TargetID, &re.Reason, &re.Description, &re.Status, &re.CreatedAt); err != nil {
			return nil, err
		}
		reports = append(reports, re)
	}
	return reports, nil
}

//--------------------------------------------------------------------------------------|

// UpdateUserRole changes the role of a specified user (e.g., to moderator or admin).
func (r *sqlRepository) UpdateUserRole(ctx context.Context, userID int, role string) error {
	_, err := r.db.ExecContext(ctx, "UPDATE users SET role = ? WHERE id = ?", role, userID)
	if err != nil {
		return fmt.Errorf("update user role failed: %w", err)
	}
	return nil
}

//--------------------------------------------------------------------------------------|

// ResolveModRequest updates the status of a moderator promotion request.
func (r *sqlRepository) ResolveModRequest(ctx context.Context, userID int, status string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE moderator_requests 
		SET status = ?
		WHERE user_id = ?`, status, userID)
	if err != nil {
		return fmt.Errorf("resolve moderator request failed: %w", err)
	}
	return nil
}

//--------------------------------------------------------------------------------------|

// ResolveReport updates the status of a content report.
func (r *sqlRepository) ResolveReport(ctx context.Context, reportID int, status string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE reports 
		SET status = ?
		WHERE id = ?`, status, reportID)
	if err != nil {
		return fmt.Errorf("resolve report failed: %w", err)
	}
	return nil
}
