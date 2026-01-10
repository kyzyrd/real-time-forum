// Package auth provides authentication and authorization functionality
// including user registration, login, logout, session management,
// and OAuth integration with Google and GitHub providers.
package auth

import "forum/internal/models"

//--------------------------------------------------------------------------------------|

// CanManageContent checks if a user has permission to modify or delete content.
// Admins and Moderators can manage all content. Users can only manage their own.
func CanManageContent(identity *models.UserIdentity, authorID int) bool {
	if identity.Role == models.RoleAdmin || identity.Role == models.RoleModerator {
		return true
	}
	return identity.ID > 0 && identity.ID == authorID
}
