// Package auth provides authentication and authorization functionality
// including user registration, login, logout, session management,
// and OAuth integration with Google and GitHub providers.
package auth

import (
	"forum/internal/models"
	"testing"
)

//--------------------------------------------------------------------------------------|

// TestCanManageContent verifies authorization logic for content management,
// ensuring admins, moderators, and content owners have appropriate permissions.
func TestCanManageContent(t *testing.T) {
	tests := []struct {
		name     string
		identity *models.UserIdentity
		authorID int
		want     bool
	}{
		{"Admin always can", &models.UserIdentity{ID: 1, Role: models.RoleAdmin}, 2, true},
		{"Moderator always can", &models.UserIdentity{ID: 3, Role: models.RoleModerator}, 4, true},
		{"Owner can", &models.UserIdentity{ID: 5, Role: models.RoleUser}, 5, true},
		{"Guest cannot", &models.UserIdentity{ID: 0, Role: models.RoleUser}, 5, false},
		{"Other user cannot", &models.UserIdentity{ID: 6, Role: models.RoleUser}, 5, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CanManageContent(tt.identity, tt.authorID); got != tt.want {
				t.Errorf("CanManageContent() = %v, want %v", got, tt.want)
			}
		})
	}
}
