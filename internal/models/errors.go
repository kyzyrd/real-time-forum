package models

import "errors"

//--------------------------------------------------------------------------------------|

var (
	ErrSessionNotFound       = errors.New("session not found")
	ErrPostNotFound          = errors.New("post not found")
	ErrCommentNotFound       = errors.New("comment not found")
	ErrParentCommentNotFound = errors.New("parent comment not found")
	ErrUserNotFound          = errors.New("user not found")
	ErrUniqueConstraint      = errors.New("unique constraint violation")
	ErrForeignKeyConstraint  = errors.New("foreign key constraint violation")

	// Validation Errors
	ErrCommentDepthExceeded = errors.New("comment depth limit exceeded")
	ErrInvalidCredentials   = errors.New("invalid email or password")
	ErrInvalidEmail         = errors.New("email must be a valid format and less than 255 characters")
	ErrUserAlreadyExists    = errors.New("email or username already exists")
	ErrUsernameLength       = errors.New("username must be between 3 and 16 characters")
	ErrUsernameFormat       = errors.New("username can only contain letters, numbers, hyphens, and underscores")
	ErrPasswordLength       = errors.New("password must be between 8 and 128 characters")
	ErrPasswordComplexity   = errors.New("password must contain at least one uppercase, one lowercase, one number, and one symbol")
	ErrInvalidCategoryName  = errors.New("category name must be 1-50 characters")
	ErrInvalidPostTitle     = errors.New("post title must be 1-200 characters")
	ErrInvalidPostBody      = errors.New("post body must be 1-3000 characters")
	ErrInvalidCommentBody   = errors.New("comment body must be 1-1250 characters")
	ErrImageTooBig          = errors.New("image is too big")
	ErrInvalidImageFormat   = errors.New("invalid image format")
)
