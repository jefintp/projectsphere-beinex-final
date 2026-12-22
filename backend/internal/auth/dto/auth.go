package dto

import (
	"errors"
	"net/mail"
	"strings"

	"github.com/google/uuid"
)

type RegisterRequest struct {
	OrganizationName string `json:"organization_name"`
	ContactName      string `json:"contact_name,omitempty"`
	ContactEmail     string `json:"contact_email,omitempty"`
	ContactPhone     string `json:"contact_phone,omitempty"`
	AdminName        string `json:"admin_name"`
	Email            string `json:"email"`
	Password         string `json:"password"`
}

func (r RegisterRequest) Validate() error {
	if strings.TrimSpace(r.OrganizationName) == "" || len(strings.TrimSpace(r.OrganizationName)) > 200 {
		return errors.New("organization_name is required and must be at most 200 characters")
	}
	if strings.TrimSpace(r.AdminName) == "" || len(strings.TrimSpace(r.AdminName)) > 200 {
		return errors.New("admin_name is required and must be at most 200 characters")
	}
	if len(strings.TrimSpace(r.ContactName)) > 200 ||
		len(strings.TrimSpace(r.ContactEmail)) > 320 ||
		len(strings.TrimSpace(r.ContactPhone)) > 40 {
		return errors.New("organization contact details exceed the allowed length")
	}
	if contactEmail := strings.TrimSpace(r.ContactEmail); contactEmail != "" && !validEmail(contactEmail) {
		return errors.New("contact_email must be a valid email address")
	}
	if !validEmail(r.Email) {
		return errors.New("email must be a valid email address")
	}
	if len(r.Password) < 12 || len(r.Password) > 72 {
		return errors.New("password must be between 12 and 72 bytes")
	}
	return nil
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

func (r ChangePasswordRequest) Validate() error {
	if len(r.CurrentPassword) == 0 || len(r.CurrentPassword) > 72 ||
		len(r.NewPassword) < 12 || len(r.NewPassword) > 72 ||
		r.CurrentPassword == r.NewPassword {
		return errors.New("current_password and a different new_password are required")
	}
	return nil
}

func (r LoginRequest) Validate() error {
	if !validEmail(r.Email) || len(r.Password) == 0 || len(r.Password) > 72 {
		return errors.New("email and password are required")
	}
	return nil
}

type Profile struct {
	ID       uuid.UUID  `json:"id"`
	Name     string     `json:"name"`
	Email    string     `json:"email"`
	Role     string     `json:"role"`
	TenantID *uuid.UUID `json:"tenant_id,omitempty"`
	Tenant   string     `json:"organization_name,omitempty"`
}

type AuthResponse struct {
	AccessToken string  `json:"access_token"`
	TokenType   string  `json:"token_type"`
	ExpiresIn   int64   `json:"expires_in"`
	User        Profile `json:"user"`
}

type Principal struct {
	UserID     uuid.UUID
	SessionID  uuid.UUID
	Name       string
	Email      string
	Role       string
	TenantID   *uuid.UUID
	TenantName string
}

type TokenClaims struct {
	UserID    string
	SessionID string
	Role      string
	TenantID  *uuid.UUID
}

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func validEmail(email string) bool {
	return IsValidEmail(email)
}

func IsValidEmail(email string) bool {
	email = strings.TrimSpace(email)
	if email == "" || len(email) > 320 {
		return false
	}
	parsed, err := mail.ParseAddress(email)
	return err == nil && parsed.Address == email
}
