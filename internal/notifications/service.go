package notifications

import (
	"context"
	"encoding/json"
)

//--------------------------------------------------------------------------------------|

type Signaller interface {
	SendToUser(userID int, data []byte)
}

//--------------------------------------------------------------------------------------|

type Service struct {
	repo Repository
	hub  Signaller
}

//--------------------------------------------------------------------------------------|

func NewService(repo Repository, hub Signaller) *Service {
	return &Service{
		repo: repo,
		hub:  hub,
	}
}

//--------------------------------------------------------------------------------------|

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
