package platform

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"projectsphere/backend/ent"
	"projectsphere/backend/internal/auth"
	authdto "projectsphere/backend/internal/auth/dto"
)

type fakeRepository struct {
	setCalls int
}

func (r *fakeRepository) List(context.Context) ([]*ent.Tenant, error) {
	return nil, nil
}

func (r *fakeRepository) Get(context.Context, uuid.UUID) (*ent.Tenant, error) {
	return nil, nil
}

func (r *fakeRepository) SetStatus(context.Context, uuid.UUID, uuid.UUID, string) (*ent.Tenant, error) {
	r.setCalls++
	return &ent.Tenant{}, nil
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
