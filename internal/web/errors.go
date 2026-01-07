package web

import (
	"database/sql"
	"errors"
	"forum/internal/models"
	"forum/internal/validator"
	"net/http"
)

//--------------------------------------------------------------------------------------|

// MapError converts standard domain errors to HTTP status codes.
func MapError(err error) int {
	var se StatusError
	if errors.As(err, &se) {
		return se.Code
	}

	if errors.Is(err, sql.ErrNoRows) ||
		errors.Is(err, models.ErrPostNotFound) ||
		errors.Is(err, models.ErrCommentNotFound) ||
		errors.Is(err, models.ErrParentCommentNotFound) ||
		errors.Is(err, models.ErrUserNotFound) ||
		errors.Is(err, models.ErrForeignKeyConstraint) {
		return http.StatusNotFound
	}

	if errors.Is(err, validator.ErrInvalidCredentials) {
		return http.StatusUnauthorized
	}

	if errors.Is(err, validator.ErrUserAlreadyExists) ||
		errors.Is(err, models.ErrUniqueConstraint) {
		return http.StatusConflict
	}

	if errors.Is(err, validator.ErrUsernameLength) ||
		errors.Is(err, validator.ErrUsernameFormat) ||
		errors.Is(err, validator.ErrPasswordLength) ||
		errors.Is(err, validator.ErrPasswordComplexity) ||
		errors.Is(err, validator.ErrInvalidEmail) ||
		errors.Is(err, validator.ErrInvalidPostTitle) ||
		errors.Is(err, validator.ErrInvalidPostBody) ||
		errors.Is(err, validator.ErrInvalidCommentBody) ||
		errors.Is(err, validator.ErrInvalidCategoryName) ||
		errors.Is(err, validator.ErrImageTooBig) ||
		errors.Is(err, validator.ErrInvalidImageFormat) ||
		errors.Is(err, validator.ErrCommentDepthExceeded) {
		return http.StatusBadRequest
	}

	return http.StatusInternalServerError
}

//--------------------------------------------------------------------------------------|

// HandleError centralizes error writing for both JSON and HTML responses.
func HandleError(w http.ResponseWriter, r *http.Request, err error) {
	code := MapError(err)

	if r.Header.Get("Accept") == "application/json" || r.Header.Get("Content-Type") == "application/json" {
		msg := err.Error()
		if code == http.StatusInternalServerError {
			msg = "Internal server error"
		}
		JSONResponse(w, code, map[string]string{"error": msg})
		return
	}

	if code == http.StatusInternalServerError {
		InternalServerError(w, r, err)
	} else if code == http.StatusNotFound {
		NotFound(w, r)
	} else {
		renderStaticError(w, code, err.Error())
	}
}
