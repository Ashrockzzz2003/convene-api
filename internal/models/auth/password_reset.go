package authmodels

import (
	"errors"
	"strings"
)

type ForgotPasswordRequest struct {
	Email string `json:"email"`
}

func (r *ForgotPasswordRequest) Validate() error {
	if r == nil {
		return ErrEmailRequired
	}
	return validateEmail(r.Email)
}

type ForgotPasswordResponse struct {
	Status string `json:"status"`
}

type ResetPasswordRequest struct {
	Email    string `json:"email"`
	Code     string `json:"code"`
	Password string `json:"password"`
}

func (r *ResetPasswordRequest) Validate() error {
	if r == nil {
		return ErrEmailRequired
	}
	if err := validateEmail(r.Email); err != nil {
		return err
	}
	code := strings.TrimSpace(r.Code)
	if len(code) != 6 || strings.Trim(code, "0123456789") != "" {
		return errors.New("code must be 6 digits")
	}
	r.Code = code
	if r.Password == "" {
		return ErrPasswordRequired
	}
	if len(r.Password) < 8 || len(r.Password) > 32 {
		return errors.New("password should be between 8 and 32 characters")
	}
	return nil
}

type ResetPasswordResponse struct {
	Status string `json:"status"`
}
