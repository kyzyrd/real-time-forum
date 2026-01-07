package models

import (
	"forum/internal/validator"
)

//--------------------------------------------------------------------------------------|

func (r *RegisterRequest) Validate() error {
	if err := validator.ValidateEmail(r.Email); err != nil {
		return err
	}
	if err := validator.ValidateUsername(r.Username); err != nil {
		return err
	}
	if err := validator.ValidatePassword(r.Password); err != nil {
		return err
	}
	return nil
}

//--------------------------------------------------------------------------------------|

func (r *UpdateProfileRequest) Validate() error {
	if err := validator.ValidateEmail(r.Email); err != nil {
		return err
	}
	if r.Password != "" {
		if err := validator.ValidatePassword(r.Password); err != nil {
			return err
		}
	}
	return nil
}

//--------------------------------------------------------------------------------------|

func (p *Post) Validate() error {
	if err := validator.ValidatePostTitle(p.Title); err != nil {
		return err
	}
	if err := validator.ValidatePostBody(p.Body); err != nil {
		return err
	}
	return nil
}

//--------------------------------------------------------------------------------------|

func (c *Comment) Validate() error {
	return validator.ValidateCommentBody(c.Body)
}
