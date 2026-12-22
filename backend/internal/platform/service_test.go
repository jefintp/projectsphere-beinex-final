package platform

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"projectsphere/backend/ent"
	"projectsphere/backend/internal/auth"
	authdto "projectsphere/backend/internal/auth/dto"
)

type fakeRepository struct {
	setCalls            int
	createCalls         int
	createdName         string
	createdSlug         string
	createdContactEmail string
	createdAdminEmail   string
	createdAdminHash    string
}

func (r *fakeRepository) List(context.Context) ([]*ent.Tenant, error) {
	return nil, nil
}

func (r *fakeRepository) Get(context.Context, uuid.UUID) (*ent.Tenant, error) {
	return nil, nil
}

func (r *fakeRepository) CreateOrganization(
	_ context.Context,
	_ uuid.UUID,
	name, slug, _ string,
	contactEmail string,
	_ string,
	_ string,
	adminEmail, adminHash string,
) (*ent.Tenant, error) {
	r.createCalls++
	r.createdName = name
	r.createdSlug = slug
	r.createdContactEmail = contactEmail
	r.createdAdminEmail = adminEmail
	r.createdAdminHash = adminHash
	return &ent.Tenant{Name: name, Slug: slug}, nil
}

func (r *fakeRepository) SetStatus(context.Context, uuid.UUID, uuid.UUID, string) (*ent.Tenant, error) {
	r.setCalls++
	return &ent.Tenant{}, nil
}

func TestPlatformServiceCreatesOrganizationWithHashedInitialAdminPassword(t *testing.T) {
	repository := &fakeRepository{}
	service := NewService(repository)
	principal := authdto.Principal{UserID: uuid.New(), Role: auth.RoleSuperAdmin}

	item, err := service.CreateOrganization(context.Background(), principal, CreateOrganizationRequest{
		Name:          "Example Organization",
		ContactName:   "Taylor Admin",
		ContactEmail:  " CONTACT@EXAMPLE.COM ",
		ContactPhone:  "555-0101",
		AdminName:     "Initial Admin",
		AdminEmail:    " ADMIN@EXAMPLE.COM ",
		AdminPassword: "long-enough-password",
	})
	if err != nil {
		t.Fatalf("CreateOrganization() error = %v", err)
	}
	if item.Name != "Example Organization" || repository.createdSlug == "" {
		t.Fatalf("created organization = %+v, slug = %q", item, repository.createdSlug)
	}
	if repository.createdContactEmail != "contact@example.com" ||
		repository.createdAdminEmail != "admin@example.com" {
		t.Fatalf("emails were not normalized: contact=%q admin=%q",
			repository.createdContactEmail, repository.createdAdminEmail)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(repository.createdAdminHash), []byte("long-enough-password")); err != nil {
		t.Fatalf("repository did not receive an initial-admin password hash: %v", err)
	}
	if repository.createdAdminHash == "long-enough-password" || repository.createCalls != 1 {
		t.Fatal("repository did not receive a hash or was not called exactly once")
	}
}

func TestPlatformServiceRejectsTenantRoleAndInvalidOrganizationRequest(t *testing.T) {
	repository := &fakeRepository{}
	service := NewService(repository)
	tenantID := uuid.New()
	request := CreateOrganizationRequest{
		Name: "Example Organization", AdminName: "Initial Admin",
		AdminEmail: "admin@example.com", AdminPassword: "long-enough-password",
	}
	_, err := service.CreateOrganization(context.Background(), authdto.Principal{
		UserID: uuid.New(), Role: auth.RoleOrganizationAdmin, TenantID: &tenantID,
	}, request)
	if err != auth.ErrForbidden {
		t.Fatalf("tenant role create error = %v, want forbidden", err)
	}
	request.AdminPassword = "short"
	_, err = service.CreateOrganization(context.Background(), authdto.Principal{
		UserID: uuid.New(), Role: auth.RoleSuperAdmin,
	}, request)
	if err != auth.ErrInvalidRequest {
		t.Fatalf("invalid create request error = %v, want invalid request", err)
	}
	if repository.createCalls != 0 {
		t.Fatal("repository was called for an unauthorized or invalid request")
	}
}

func TestPlatformServiceRequiresSuperAdmin(t *testing.T) {
	repository := &fakeRepository{}
	service := NewService(repository)
	tenantID, userID := uuid.New(), uuid.New()

	_, err := service.SetStatus(context.Background(), authdto.Principal{
		UserID:   userID,
		Role:     auth.RoleOrganizationAdmin,
		TenantID: &tenantID,
	}, tenantID, UpdateStatusRequest{Status: "INACTIVE"})
	if err != auth.ErrForbidden {
		t.Fatalf("SetStatus() error = %v, want forbidden", err)
	}
	if repository.setCalls != 0 {
		t.Fatal("repository called for a tenant role")
	}
}

func TestPlatformServiceRejectsInvalidStatus(t *testing.T) {
	repository := &fakeRepository{}
	service := NewService(repository)

	_, err := service.SetStatus(context.Background(), authdto.Principal{
		UserID: uuid.New(),
		Role:   auth.RoleSuperAdmin,
	}, uuid.New(), UpdateStatusRequest{Status: "UNKNOWN"})
	if err != auth.ErrInvalidRequest {
		t.Fatalf("SetStatus() error = %v, want invalid request", err)
	}
	if repository.setCalls != 0 {
		t.Fatal("repository called with invalid status")
	}
}

func TestPlatformServiceAllowsSuperAdminStatusChange(t *testing.T) {
	repository := &fakeRepository{}
	service := NewService(repository)

	_, err := service.SetStatus(context.Background(), authdto.Principal{
		UserID: uuid.New(),
		Role:   auth.RoleSuperAdmin,
	}, uuid.New(), UpdateStatusRequest{Status: "INACTIVE"})
	if err != nil {
		t.Fatalf("SetStatus() error = %v", err)
	}
	if repository.setCalls != 1 {
		t.Fatalf("repository calls = %d, want 1", repository.setCalls)
	}
}
