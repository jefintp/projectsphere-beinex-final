package dto

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"projectsphere/backend/internal/auth"
	authdto "projectsphere/backend/internal/auth/dto"
)

const (
	DefaultPageSize = 20
	MaxPageSize     = 100
	MaxPageNumber   = 1000000
)

type OrganizationResponse struct {
	ID           uuid.UUID `json:"id"`
	Slug         string    `json:"slug"`
	Name         string    `json:"name"`
	ContactName  string    `json:"contact_name"`
	ContactEmail string    `json:"contact_email"`
	ContactPhone string    `json:"contact_phone"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type UpdateOrganizationRequest struct {
	Name         string `json:"name"`
	ContactName  string `json:"contact_name"`
	ContactEmail string `json:"contact_email"`
	ContactPhone string `json:"contact_phone"`
}

func (r UpdateOrganizationRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" || len(strings.TrimSpace(r.Name)) > 200 {
		return errors.New("name is required and must be at most 200 characters")
	}
	if len(strings.TrimSpace(r.ContactName)) > 200 ||
		len(strings.TrimSpace(r.ContactEmail)) > 320 ||
		len(strings.TrimSpace(r.ContactPhone)) > 40 {
		return errors.New("organization contact details exceed the allowed length")
	}
	if contactEmail := strings.TrimSpace(r.ContactEmail); contactEmail != "" &&
		!authdto.IsValidEmail(contactEmail) {
		return errors.New("contact_email must be a valid email address")
	}
	return nil
}

type CreateUserRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	RoleCode string `json:"role_code"`
}

func (r CreateUserRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" || len(strings.TrimSpace(r.Name)) > 200 {
		return errors.New("name is required and must be at most 200 characters")
	}
	if !authdto.IsValidEmail(r.Email) {
		return errors.New("email must be a valid email address")
	}
	if len(r.Password) < 12 || len(r.Password) > 72 {
		return errors.New("password must be between 12 and 72 bytes")
	}
	if !auth.IsTenantRole(r.RoleCode) {
		return errors.New("role_code must be a tenant role")
	}
	return nil
}

type UpdateUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (r UpdateUserRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" || len(strings.TrimSpace(r.Name)) > 200 {
		return errors.New("name is required and must be at most 200 characters")
	}
	if !authdto.IsValidEmail(r.Email) {
		return errors.New("email must be a valid email address")
	}
	return nil
}

type ChangeUserRoleRequest struct {
	RoleCode string `json:"role_code"`
}

func (r ChangeUserRoleRequest) Validate() error {
	if !auth.IsTenantRole(r.RoleCode) {
		return errors.New("role_code must be a tenant role")
	}
	return nil
}

type UserResponse struct {
	ID               uuid.UUID `json:"id"`
	Name             string    `json:"name"`
	Email            string    `json:"email"`
	RoleCode         string    `json:"role_code"`
	MembershipStatus string    `json:"membership_status"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type UserListResponse struct {
	Users    []UserResponse `json:"users"`
	Page     int            `json:"page"`
	PageSize int            `json:"page_size"`
	Total    int            `json:"total"`
}

func ValidatePagination(page, pageSize int) error {
	if page < 1 || page > MaxPageNumber || pageSize < 1 || pageSize > MaxPageSize {
		return errors.New("page or page_size is outside the permitted range")
	}
	return nil
}
