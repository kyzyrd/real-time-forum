// Package notifications provides user notification functionality
// for likes, dislikes, and comments on user content.
package notifications

import (
	"context"
	"encoding/json"
)

//--------------------------------------------------------------------------------------|

// Signaller defines the interface for sending real-time signals to users (e.g., via WebSocket).
type Signaller interface {
	// SendToUser sends the provided data to a specific user.
	SendToUser(userID int, data []byte)
}

// Service provides higher-level notification functionality, coordinating between
// database storage and real-time signalling.
type Service struct {
	repo Repository
	hub  Signaller
}

// NewService creates a new notifications service.
func NewService(repo Repository, hub Signaller) *Service {
	return &Service{
		repo: repo,
		hub:  hub,
	}
}

//--------------------------------------------------------------------------------------|

// Notify creates a notification in the database and sends a real-time signal to the target user.
func (s *Service) Notify(ctx context.Context, userID, actorID int, actorUsername string, targetType string, targetID int, notifType string) {
	// 1. Create DB notification
	_ = s.repo.CreateNotification(ctx, userID, actorID, targetType, targetID, notifType)

	// 2. Send real-time signal via WebSocket
	if s.hub != nil {
		notif := map[string]interface{}{
			"type": "notification",
			"data": map[string]interface{}{
				"type":           notifType,
				"actor_username": actorUsername,
				"target_type":    targetType,
				"target_id":      targetID,
			},
		}
		b, _ := json.Marshal(notif)
		s.hub.SendToUser(userID, b)
	}
}
