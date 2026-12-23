package service

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"projectsphere/backend/ent"
	"projectsphere/backend/ent/membership"
	"projectsphere/backend/internal/auth"
	authdto "projectsphere/backend/internal/auth/dto"
	"projectsphere/backend/internal/organization/dto"
	"projectsphere/backend/internal/organization/repository"
)

type fakeRepository struct {
	createTenantID  uuid.UUID
	createName      string
	createEmail     string
	createHash      string
	createRole      string
	createCalls     int
	changeCalls     int
	deactivateCalls int
}

func (*fakeRepository) GetOrganization(context.Context, uuid.UUID) (*ent.Tenant, error) {
	return nil, nil
}

func (*fakeRepository) UpdateOrganization(
	context.Context,
	uuid.UUID,
	string,
	string,
	string,
	string,
) (*ent.Tenant, error) {
	return nil, nil
}

func (*fakeRepository) ListUsers(context.Context, uuid.UUID, int, int, string) ([]*repository.ManagedUser, int, error) {
	return nil, 0, nil
}

func (r *fakeRepository) CreateUser(
	_ context.Context,
	tenantID uuid.UUID,
	name string,
	email string,
	passwordHash string,
	roleCode string,
) (*repository.ManagedUser, error) {
	r.createCalls++
	r.createTenantID = tenantID
	r.createName = name
	r.createEmail = email
	r.createHash = passwordHash
	r.createRole = roleCode
	return &repository.ManagedUser{
		User:       &ent.User{ID: uuid.New(), Name: name, Email: email},
		Membership: &ent.Membership{Status: membership.StatusACTIVE},
		RoleCode:   roleCode,
	}, nil
}

func (*fakeRepository) UpdateUser(context.Context, uuid.UUID, uuid.UUID, string, string) (*repository.ManagedUser, error) {
	return nil, nil
}

func (r *fakeRepository) ChangeUserRole(
	context.Context,
	uuid.UUID,
	uuid.UUID,
	string,
) (*repository.ManagedUser, error) {
	r.changeCalls++
	return nil, nil
}

func (r *fakeRepository) DeactivateUser(context.Context, uuid.UUID, uuid.UUID) (*repository.ManagedUser, error) {
	r.deactivateCalls++
	return nil, nil
}

func (*fakeRepository) ActivateUser(context.Context, uuid.UUID, uuid.UUID) (*repository.ManagedUser, error) {
	return nil, nil
}

func TestCreateUserHashesPasswordAndUsesAuthenticatedTenant(t *testing.T) {
	repo := &fakeRepository{}
	service := New(repo)
	tenantID := uuid.New()
	principal := authdto.Principal{
		UserID:   uuid.New(),
		Role:     auth.RoleOrganizationAdmin,
		TenantID: &tenantID,
	}
	response, err := service.CreateUser(context.Background(), principal, dto.CreateUserRequest{
		Name:     "Team Member",
		Email:    " Member@Example.com ",
		Password: "long-enough-password",
		RoleCode: auth.RoleTeamMember,
	})
	if err != nil {
		t.Fatalf("CreateUser() error = %v", err)
	}
	if repo.createTenantID != tenantID {
		t.Fatalf("repository tenant = %s, want authenticated tenant %s", repo.createTenantID, tenantID)
	}
	if repo.createName != "Team Member" || repo.createEmail != "member@example.com" {
		t.Fatalf("repository received unnormalized user details: name=%q email=%q", repo.createName, repo.createEmail)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(repo.createHash), []byte("long-enough-password")); err != nil {
		t.Fatalf("repository did not receive a valid password hash: %v", err)
	}
	if repo.createHash == "long-enough-password" || repo.createRole != auth.RoleTeamMember {
		t.Fatal("password was not hashed or the requested tenant role was not used")
	}
	if response.RoleCode != auth.RoleTeamMember || response.Email != "member@example.com" {
		t.Fatalf("unexpected user response: %+v", response)
	}
}

func TestOrganizationAdminCannotManageAndAssignSuperAdmin(t *testing.T) {
	repo := &fakeRepository{}
	service := New(repo)
	superAdmin := authdto.Principal{Role: auth.RoleSuperAdmin, TenantID: nil}
	_, err := service.CreateUser(context.Background(), superAdmin, dto.CreateUserRequest{
		Name:     "Platform User",
		Email:    "platform@example.com",
		Password: "long-enough-password",
		RoleCode: auth.RoleTeamMember,
	})
	if err != auth.ErrForbidden {
		t.Fatalf("Super Admin tenant-user creation error = %v, want forbidden", err)
	}
	if repo.createCalls != 0 {
		t.Fatal("repository was called for a principal without organization-admin access")
	}

	tenantID := uuid.New()
	principal := authdto.Principal{UserID: uuid.New(), Role: auth.RoleOrganizationAdmin, TenantID: &tenantID}
	_, err = service.CreateUser(context.Background(), principal, dto.CreateUserRequest{
		Name:     "Platform User",
		Email:    "platform@example.com",
		Password: "long-enough-password",
		RoleCode: auth.RoleSuperAdmin,
	})
	if err != auth.ErrInvalidRequest {
		t.Fatalf("Super Admin role assignment error = %v, want invalid request", err)
	}
	if repo.createCalls != 0 {
		t.Fatal("repository was called to assign SUPER_ADMIN")
	}
}

func TestOrganizationAdminCannotChangeOwnRole(t *testing.T) {
	repo := &fakeRepository{}
	service := New(repo)
	userID := uuid.New()
	tenantID := uuid.New()
	_, err := service.ChangeUserRole(context.Background(), authdto.Principal{
		UserID:   userID,
		Role:     auth.RoleOrganizationAdmin,
		TenantID: &tenantID,
	}, userID, dto.ChangeUserRoleRequest{RoleCode: auth.RoleTeamMember})
	if err != auth.ErrForbidden {
		t.Fatalf("self role change error = %v, want forbidden", err)
	}
	if repo.changeCalls != 0 {
		t.Fatal("repository was called for a self role change")
	}
}

func TestOrganizationAdminCannotDeactivateOwnMembership(t *testing.T) {
	repo := &fakeRepository{}
	service := New(repo)
	userID := uuid.New()
	tenantID := uuid.New()
	_, err := service.DeactivateUser(context.Background(), authdto.Principal{
		UserID:   userID,
		Role:     auth.RoleOrganizationAdmin,
		TenantID: &tenantID,
	}, userID)
	if err != auth.ErrForbidden {
		t.Fatalf("self deactivation error = %v, want forbidden", err)
	}
	if repo.deactivateCalls != 0 {
		t.Fatal("repository was called for self deactivation")
	}
}
