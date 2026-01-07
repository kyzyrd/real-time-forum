package websocket

import (
	"context"
	"database/sql"
	"forum/internal/models"
)

//--------------------------------------------------------------------------------------|

type ChatRepository interface {
	SaveMessage(ctx context.Context, senderID, receiverID int, body string) (*models.Message, error)
	GetMessages(ctx context.Context, user1ID, user2ID, limit, offset int) ([]models.Message, error)
}

type sqlChatRepository struct {
	db *sql.DB
}

func NewChatRepository(db *sql.DB) ChatRepository {
	return &sqlChatRepository{db: db}
}

//--------------------------------------------------------------------------------------|

func (r *sqlChatRepository) SaveMessage(ctx context.Context, senderID, receiverID int, body string) (*models.Message, error) {
	msg := &models.Message{
		SenderID:   senderID,
		ReceiverID: receiverID,
		Body:       body,
	}

	query := `
		INSERT INTO messages (sender_id, receiver_id, body) 
		VALUES (?, ?, ?) 
		RETURNING id, created_at, (SELECT username FROM users WHERE id = sender_id)`

	err := r.db.QueryRowContext(ctx, query, senderID, receiverID, body).
		Scan(&msg.ID, &msg.CreatedAt, &msg.Username)

	if err != nil {
		return nil, err
	}

	return msg, nil
}

//--------------------------------------------------------------------------------------|

func (r *sqlChatRepository) GetMessages(ctx context.Context, user1ID, user2ID, limit, offset int) ([]models.Message, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT m.id, m.sender_id, m.receiver_id, u.username, m.body, m.created_at
		FROM messages m
		JOIN users u ON m.sender_id = u.id
		WHERE (m.sender_id = ? AND m.receiver_id = ?) OR (m.sender_id = ? AND m.receiver_id = ?)
		ORDER BY m.created_at DESC
		LIMIT ? OFFSET ?`,
		user1ID, user2ID, user2ID, user1ID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var msgs []models.Message
	for rows.Next() {
		var m models.Message
		if err := rows.Scan(&m.ID, &m.SenderID, &m.ReceiverID, &m.Username, &m.Body, &m.CreatedAt); err != nil {
			return nil, err
		}
		msgs = append(msgs, m)
	}
	return msgs, nil
}
