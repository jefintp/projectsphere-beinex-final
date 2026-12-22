package platform

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	authdto "projectsphere/backend/internal/auth/dto"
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

type CreateOrganizationRequest struct {
	Name          string `json:"name"`
	ContactName   string `json:"contact_name"`
	ContactEmail  string `json:"contact_email"`
	ContactPhone  string `json:"contact_phone"`
	AdminName     string `json:"admin_name"`
	AdminEmail    string `json:"admin_email"`
	AdminPassword string `json:"admin_password"`
}

func (r CreateOrganizationRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" || len(strings.TrimSpace(r.Name)) > 200 ||
		strings.TrimSpace(r.AdminName) == "" || len(strings.TrimSpace(r.AdminName)) > 200 {
		return errors.New("organization and administrator names are required and must be at most 200 characters")
	}
	if !authdto.IsValidEmail(r.AdminEmail) {
		return errors.New("admin_email must be a valid email address")
	}
	if len(r.AdminPassword) < 12 || len(r.AdminPassword) > 72 {
		return errors.New("admin_password must be between 12 and 72 bytes")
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

type UpdateStatusRequest struct {
	Status string `json:"status"`
}

type OrganizationsResponse struct {
	Organizations []OrganizationResponse `json:"organizations"`
}
