// Package validator provides input validation functions for user data
// including email, username, password, and content validation.
package validator

import (
	"forum/internal/models"
	"regexp"
	"strings"
)

//--------------------------------------------------------------------------------------|

var (
	// reEmail matches standard email formats. Limit set to 254 chars for domain compliance.
	reEmail = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,63}$`)
	// reUsername allows alphanumeric characters, underscores, and hyphens.
	reUsername = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
)

var (
	// Complexity checking patterns for passwords.
	rePasswordHasLower  = regexp.MustCompile(`[a-z]`)
	rePasswordHasUpper  = regexp.MustCompile(`[A-Z]`)
	rePasswordHasDigit  = regexp.MustCompile(`\d`)
	rePasswordHasSymbol = regexp.MustCompile(`[^a-zA-Z\d\s]`)
)

//--------------------------------------------------------------------------------------|

func ValidateEmail(email string) error {
	trimmedEmail := strings.TrimSpace(email)
	if len([]rune(trimmedEmail)) > 254 {
		return models.ErrInvalidEmail
	}
	if !reEmail.MatchString(trimmedEmail) {
		return models.ErrInvalidEmail
	}
	return nil
}

//--------------------------------------------------------------------------------------|

func ValidateUsername(username string) error {
	trimmedUsername := strings.TrimSpace(username)
	if len([]rune(trimmedUsername)) < 3 || len([]rune(trimmedUsername)) > 16 {
		return models.ErrUsernameLength
	}
	if !reUsername.MatchString(trimmedUsername) {
		return models.ErrUsernameFormat
	}
	return nil
}

//--------------------------------------------------------------------------------------|

func ValidatePassword(password string) error {
	const minLen = 8
	const maxLen = 128

	passwordRunes := []rune(password)

	if len(passwordRunes) < minLen ||
		len(passwordRunes) > maxLen {
		return models.ErrPasswordLength
	}
	if !rePasswordHasLower.MatchString(password) {
		return models.ErrPasswordComplexity
	}
	if !rePasswordHasUpper.MatchString(password) {
		return models.ErrPasswordComplexity
	}
	if !rePasswordHasDigit.MatchString(password) {
		return models.ErrPasswordComplexity
	}
	if !rePasswordHasSymbol.MatchString(password) {
		return models.ErrPasswordComplexity
	}
	return nil
}

//--------------------------------------------------------------------------------------|

func ValidateCategoryName(name string) error {
	trimmedCatName := strings.TrimSpace(name)
	if len([]rune(trimmedCatName)) < 1 || len([]rune(trimmedCatName)) > 50 {
		return models.ErrInvalidCategoryName
	}
	return nil
}

//--------------------------------------------------------------------------------------|

func ValidatePostTitle(title string) error {
	trimmedTitle := strings.TrimSpace(title)
	if len([]rune(trimmedTitle)) < 1 || len([]rune(trimmedTitle)) > 200 {
		return models.ErrInvalidPostTitle
	}
	return nil
}

//--------------------------------------------------------------------------------------|

func ValidatePostBody(body string) error {
	trimmedBody := strings.TrimSpace(body)
	if len([]rune(trimmedBody)) < 1 || len([]rune(trimmedBody)) > 3000 {
		return models.ErrInvalidPostBody
	}
	return nil
}

//--------------------------------------------------------------------------------------|

func ValidateCommentBody(body string) error {
	trimmedBody := strings.TrimSpace(body)
	if len([]rune(trimmedBody)) < 1 || len([]rune(trimmedBody)) > 1250 {
		return models.ErrInvalidCommentBody
	}
	return nil
}

//--------------------------------------------------------------------------------------|

func ValidateRegister(r *models.RegisterRequest) error {
	if err := ValidateEmail(r.Email); err != nil {
		return err
	}
	if err := ValidateUsername(r.Username); err != nil {
		return err
	}
	if err := ValidatePassword(r.Password); err != nil {
		return err
	}
	return nil
}

func ValidateUpdateProfile(r *models.UpdateProfileRequest) error {
	if err := ValidateEmail(r.Email); err != nil {
		return err
	}
	if r.Password != "" {
		if err := ValidatePassword(r.Password); err != nil {
			return err
		}
	}
	return nil
}

func ValidatePost(p *models.Post) error {
	if err := ValidatePostTitle(p.Title); err != nil {
		return err
	}
	if err := ValidatePostBody(p.Body); err != nil {
		return err
	}
	return nil
}

func ValidateComment(c *models.Comment) error {
	return ValidateCommentBody(c.Body)
}
