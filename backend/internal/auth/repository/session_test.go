package repository

import (
	"testing"

	"projectsphere/backend/ent"
	"projectsphere/backend/ent/membership"
	"projectsphere/backend/ent/tenant"
	"projectsphere/backend/ent/user"
	"projectsphere/backend/internal/auth"
	"projectsphere/backend/internal/auth/dto"

	"github.com/google/uuid"
)

func TestPrincipalForSessionRejectsInactiveAndCrossTenantIdentities(t *testing.T) {
	userID := uuid.New()
	tenantID := uuid.New()
	sessionID := uuid.New()
	claims := dto.TokenClaims{
		UserID:    userID.String(),
		SessionID: sessionID.String(),
		Role:      auth.RoleTeamMember,
		TenantID:  &tenantID,
	}
	activeUser := &ent.User{
		ID:       userID,
		Name:     "Team Member",
		Email:    "member@example.com",
		IsActive: true,
	}
	activeMembership := &ent.Membership{
		UserID:   userID,
		TenantID: tenantID,
		Status:   membership.StatusACTIVE,
		Edges: ent.MembershipEdges{
			Tenant: &ent.Tenant{ID: tenantID, Status: tenant.StatusACTIVE, Name: "Example Org"},
			Role:   &ent.Role{Code: auth.RoleTeamMember},
		},
	}

	inactiveUser := *activeUser
	inactiveUser.IsActive = false
	if _, err := principalForSession(&inactiveUser, sessionID, claims, activeMembership); err != auth.ErrInvalidToken {
		t.Fatalf("inactive user error = %v, want invalid token", err)
	}

	inactiveTenantMembership := *activeMembership
	inactiveTenantMembership.Edges.Tenant = &ent.Tenant{ID: tenantID, Status: tenant.StatusINACTIVE}
	if _, err := principalForSession(activeUser, sessionID, claims, &inactiveTenantMembership); err != auth.ErrInvalidToken {
		t.Fatalf("inactive tenant error = %v, want invalid token", err)
	}

	otherTenantID := uuid.New()
	if _, err := principalForSession(activeUser, sessionID, claims, &ent.Membership{
		UserID:   userID,
		TenantID: otherTenantID,
		Status:   membership.StatusACTIVE,
		Edges:    activeMembership.Edges,
	}); err != auth.ErrInvalidToken {
		t.Fatalf("cross-tenant membership error = %v, want invalid token", err)
	}

	principal, err := principalForSession(activeUser, sessionID, claims, activeMembership)
	if err != nil {
		t.Fatalf("valid tenant identity was rejected: %v", err)
	}
	if principal.UserID != userID || principal.SessionID != sessionID ||
		principal.TenantID == nil || *principal.TenantID != tenantID {
		t.Fatalf("trusted principal has unexpected identity fields: %+v", principal)
	}
}

func TestPrincipalForSessionKeepsSuperAdminOutOfTenantContext(t *testing.T) {
	userID := uuid.New()
	sessionID := uuid.New()
	platformRole := user.PlatformRoleSUPER_ADMIN
	account := &ent.User{ID: userID, IsActive: true, PlatformRole: &platformRole}
	claims := dto.TokenClaims{
		UserID:    userID.String(),
		SessionID: sessionID.String(),
		Role:      auth.RoleSuperAdmin,
	}

	principal, err := principalForSession(account, sessionID, claims, nil)
	if err != nil {
		t.Fatalf("valid Super Admin identity was rejected: %v", err)
	}
	if principal.TenantID != nil || principal.Role != auth.RoleSuperAdmin {
		t.Fatalf("Super Admin received tenant context: %+v", principal)
	}

	tenantID := uuid.New()
	claims.TenantID = &tenantID
	if _, err := principalForSession(account, sessionID, claims, nil); err != auth.ErrInvalidToken {
		t.Fatalf("Super Admin tenant claim error = %v, want invalid token", err)
	}
}
