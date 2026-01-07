package auth

import (
	"context"
	"forum/internal/models"
	"forum/internal/testutil"
	"forum/internal/validator"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

//--------------------------------------------------------------------------------------|

func TestAuthRepository(t *testing.T) {
	db := testutil.SetupDB(t, testutil.UserSchema)
	defer db.Close()

	repo := NewRepository(db, NewHasher())
	ctx := context.Background()

	t.Run("Register and Login", func(t *testing.T) {
		email := "test@example.com"
		username := "testuser"
		password := "Password123!"

		// Test Registration
		user, err := repo.Register(ctx, email, username, password, 25, "male", "Test", "User")
		if err != nil {
			t.Fatalf("Register() error = %v", err)
		}
		if user.Email != email || user.Username != username {
			t.Errorf("Register() user = %v, want email %s, username %s", user, email, username)
		}

		// Test Duplicate Registration
		_, err = repo.Register(ctx, email, "otheruser", password, 30, "female", "Other", "Tester")
		if err == nil || err != validator.ErrUserAlreadyExists {
			t.Errorf("Register() duplicate email error = %v, want %v", err, validator.ErrUserAlreadyExists)
		}

		// Test Login Success
		loggedIn, err := repo.Login(ctx, email, password)
		if err != nil {
			t.Fatalf("Login() error = %v", err)
		}
		if loggedIn.ID != user.ID {
			t.Errorf("Login() user ID = %d, want %d", loggedIn.ID, user.ID)
		}

		// Test Login Failure (Wrong Password)
		_, err = repo.Login(ctx, email, "WrongPass123!")
		if err == nil || err != validator.ErrInvalidCredentials {
			t.Errorf("Login() wrong password error = %v, want %v", err, validator.ErrInvalidCredentials)
		}

		// Test Login Failure (Wrong Email)
		_, err = repo.Login(ctx, "nonexistent@example.com", password)
		if err == nil || err != validator.ErrInvalidCredentials {
			t.Errorf("Login() wrong email error = %v, want %v", err, validator.ErrInvalidCredentials)
		}
	})

	t.Run("OAuth Flow", func(t *testing.T) {
		provider := "google"
		oauthID := "google-123"
		email := "oauth@example.com"
		username := "oauthuser"

		// Test CreateOAuthUser
		user, err := repo.CreateOAuthUser(ctx, username, email, provider, oauthID)
		if err != nil {
			t.Fatalf("CreateOAuthUser() error = %v", err)
		}
		if user.Email != email {
			t.Errorf("CreateOAuthUser() email = %s, want %s", user.Email, email)
		}

		// Test GetByOAuthID
		found, err := repo.GetByOAuthID(ctx, provider, oauthID)
		if err != nil {
			t.Fatalf("GetByOAuthID() error = %v", err)
		}
		if found.ID != user.ID {
			t.Errorf("GetByOAuthID() ID = %d, want %d", found.ID, user.ID)
		}

		// Test LinkOAuth
		newProvider := "github"
		newOAuthID := "github-456"
		err = repo.LinkOAuth(ctx, user.ID, newProvider, newOAuthID)
		if err != nil {
			t.Fatalf("LinkOAuth() error = %v", err)
		}

		foundNew, _ := repo.GetByOAuthID(ctx, newProvider, newOAuthID)
		if foundNew.ID != user.ID {
			t.Errorf("GetByOAuthID(new) ID = %d, want %d", foundNew.ID, user.ID)
		}

		// Test GetByOAuthID non-existent
		_, err = repo.GetByOAuthID(ctx, "none", "none")
		if err == nil {
			t.Error("GetByOAuthID(none) should return error")
		}

		// Test LinkOAuth non-existent user
		err = repo.LinkOAuth(ctx, 9999, "google", "id")
		if err == nil {
			t.Error("LinkOAuth(9999) should return error")
		}
	})

	t.Run("Update Profile", func(t *testing.T) {
		user, _ := repo.Register(ctx, "profile@example.com", "profileuser", "Pass123!", 20, "nb", "F", "L")

		req := &models.UpdateProfileRequest{
			Email:     "new@example.com",
			FirstName: "Updated",
			LastName:  "Name",
			Age:       30,
			Gender:    "female",
			Password:  "NewPass123!",
		}

		updated, err := repo.UpdateProfile(ctx, user.ID, req)
		if err != nil {
			t.Fatalf("UpdateProfile() error = %v", err)
		}

		if updated.Email != req.Email || updated.FirstName != req.FirstName || updated.Age != req.Age {
			t.Errorf("UpdateProfile() returned unexpected data: %+v", updated)
		}

		// Verify login with new password
		_, err = repo.Login(ctx, req.Email, "NewPass123!")
		if err != nil {
			t.Errorf("Login with new password failed: %v", err)
		}

		// Test duplicate email update
		repo.Register(ctx, "taken@example.com", "takenuser", "Pass123!", 20, "m", "F", "L")
		req.Email = "taken@example.com"
		_, err = repo.UpdateProfile(ctx, user.ID, req)
		if err == nil || err != validator.ErrUserAlreadyExists {
			t.Errorf("UpdateProfile() duplicate email error = %v, want %v", err, validator.ErrUserAlreadyExists)
		}
	})

	t.Run("Utility Methods", func(t *testing.T) {
		user, _ := repo.GetByEmail(ctx, "test@example.com")
		if user == nil {
			t.Fatal("GetByEmail() failed to find user")
		}

		foundByID, _ := repo.GetByID(ctx, user.ID)
		if foundByID.ID != user.ID {
			t.Errorf("GetByID() ID = %d, want %d", foundByID.ID, user.ID)
		}

		// Non-existent cases
		_, err := repo.GetByEmail(ctx, "nonexistent@example.com")
		if err == nil {
			t.Error("GetByEmail(nonexistent) should return error")
		}

		_, err = repo.GetByID(ctx, 9999)
		if err == nil {
			t.Error("GetByID(nonexistent) should return error")
		}
	})
}
