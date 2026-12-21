package service

import (
	"context"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
	"projectsphere/backend/ent"
	"projectsphere/backend/ent/membership"
	"projectsphere/backend/ent/tenant"
	"projectsphere/backend/ent/user"
	"projectsphere/backend/internal/auth"
	"projectsphere/backend/internal/auth/dto"
	"projectsphere/backend/internal/auth/repository"
	"projectsphere/backend/internal/auth/token"

	"github.com/google/uuid"
)

type registrationRepository struct {
	email        string
	passwordHash string
}

func (r *registrationRepository) Register(
	_ context.Context,
	_ string,
	_ string,
	_ string,
	email string,
	passwordHash string,
) (repository.Registration, error) {
	r.email = email
	r.passwordHash = passwordHash
	return repository.Registration{
		UserID:      uuid.New(),
		TenantID:    uuid.New(),
		UserName:    "Admin User",
		Email:       email,
		TenantName:  "Example Org",
		InitialRole: "ORGANIZATION_ADMIN",
	}, nil
}

func (*registrationRepository) FindAccountByEmail(context.Context, string) (*repository.Account, error) {
	return nil, nil
}

func (*registrationRepository) CreateSession(context.Context, uuid.UUID, uuid.UUID, time.Time) error {
	return nil
}

func (*registrationRepository) ResolveSession(context.Context, dto.TokenClaims) (dto.Principal, error) {
	return dto.Principal{}, nil
}

func (*registrationRepository) RevokeSession(context.Context, dto.Principal, time.Time) error {
	return nil
}

func TestRegisterNormalizesEmailAndStoresOnlyPasswordHash(t *testing.T) {
	repository := &registrationRepository{}
	manager, err := token.NewManager([]byte("0123456789abcdef0123456789abcdef"), "projectsphere-test", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	authService := New(repository, manager)

	profile, err := authService.Register(context.Background(), dto.RegisterRequest{
		OrganizationName: "Example Org",
		AdminName:        "Admin User",
		Email:            " Admin@Example.com ",
		Password:         "long-enough-password",
	})
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if repository.email != "admin@example.com" {
		t.Fatalf("email stored = %q, want normalized email", repository.email)
	}
	if repository.passwordHash == "long-enough-password" {
		t.Fatal("Register() passed the plaintext password to the repository")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(repository.passwordHash), []byte("long-enough-password")); err != nil {
		t.Fatalf("stored hash does not verify the submitted password: %v", err)
	}
	if profile.Role != "ORGANIZATION_ADMIN" || profile.TenantID == nil {
		t.Fatalf("registration profile lacks the initial organization role: %+v", profile)
	}
}

func TestActiveIdentityRejectsInactiveAndAmbiguousTenantMemberships(t *testing.T) {
	activeMembership := func(tenantStatus tenant.Status) *ent.Membership {
		return &ent.Membership{
			Status:   membership.StatusACTIVE,
			TenantID: uuid.New(),
			Edges: ent.MembershipEdges{
				Tenant: &ent.Tenant{Status: tenantStatus},
				Role:   &ent.Role{Code: "TEAM_MEMBER"},
			},
		}
	}

	inactiveTenant := &repository.Account{
		User:        &ent.User{},
		Memberships: []*ent.Membership{activeMembership(tenant.StatusINACTIVE)},
	}
	if _, _, _, err := activeIdentity(inactiveTenant); err != auth.ErrInvalidLogin {
		t.Fatalf("inactive tenant login error = %v, want invalid credentials", err)
	}

	multipleTenants := &repository.Account{
		User: &ent.User{},
		Memberships: []*ent.Membership{
			activeMembership(tenant.StatusACTIVE),
			activeMembership(tenant.StatusACTIVE),
		},
	}
	if _, _, _, err := activeIdentity(multipleTenants); err != auth.ErrTenantContext {
		t.Fatalf("multi-tenant login error = %v, want organization selection error", err)
	}

	platformRole := user.PlatformRoleSUPER_ADMIN
	superAdmin := &repository.Account{User: &ent.User{PlatformRole: &platformRole}}
	roleCode, tenantID, _, err := activeIdentity(superAdmin)
	if err != nil || roleCode != "SUPER_ADMIN" || tenantID != nil {
		t.Fatalf("super admin identity = (%q, %v, %v), want platform-only identity", roleCode, tenantID, err)
	}
}
