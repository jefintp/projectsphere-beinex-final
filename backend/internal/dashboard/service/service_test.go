package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"projectsphere/backend/internal/auth"
	"projectsphere/backend/internal/auth/authorization"
	authdto "projectsphere/backend/internal/auth/dto"
	"projectsphere/backend/internal/dashboard/dto"
)

type dashboardRepository struct {
	called       string
	tenantID     uuid.UUID
	managerID    uuid.UUID
	projectScope authorization.ProjectScope
	taskScope    authorization.TaskScope
	err          error
}

func (r *dashboardRepository) SuperAdminSummary(context.Context) (dto.SuperAdminMetrics, error) {
	r.called = "super_admin"
	return dto.SuperAdminMetrics{TotalOrganizations: 3}, r.err
}

func (r *dashboardRepository) OrganizationAdminSummary(
	_ context.Context,
	tenantID uuid.UUID,
) (dto.OrganizationAdminMetrics, error) {
	r.called = "organization_admin"
	r.tenantID = tenantID
	return dto.OrganizationAdminMetrics{TotalProjects: 2}, r.err
}

func (r *dashboardRepository) ProjectManagerSummary(
	_ context.Context,
	managerID uuid.UUID,
	projectScope authorization.ProjectScope,
	taskScope authorization.TaskScope,
) (dto.ProjectManagerMetrics, error) {
	r.called = "project_manager"
	r.managerID = managerID
	r.projectScope = projectScope
	r.taskScope = taskScope
	return dto.ProjectManagerMetrics{ManagedProjects: 2}, r.err
}

func (r *dashboardRepository) TeamMemberSummary(
	_ context.Context,
	scope authorization.TaskScope,
) (dto.TeamMemberMetrics, error) {
	r.called = "team_member"
	r.taskScope = scope
	return dto.TeamMemberMetrics{AssignedTasks: 1}, r.err
}

type dashboardAuthorizer struct {
	projectScope authorization.ProjectScope
	taskScope    authorization.TaskScope
	err          error
}

func (a dashboardAuthorizer) ProjectScopeFor(
	context.Context,
	authdto.Principal,
) (authorization.ProjectScope, error) {
	return a.projectScope, a.err
}

func (a dashboardAuthorizer) TaskScopeFor(
	context.Context,
	authdto.Principal,
) (authorization.TaskScope, error) {
	return a.taskScope, a.err
}

func TestGetUsesOnlyPlatformMetricsForSuperAdmin(t *testing.T) {
	repository := &dashboardRepository{}
	service := New(repository, dashboardAuthorizer{})

	response, err := service.Get(context.Background(), authdto.Principal{Role: auth.RoleSuperAdmin})
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if response.Role != auth.RoleSuperAdmin || response.SuperAdmin == nil {
		t.Fatalf("response does not contain Super Admin metrics: %+v", response)
	}
	if response.OrganizationAdmin != nil || response.ProjectManager != nil || response.TeamMember != nil {
		t.Fatalf("Super Admin response exposed tenant metrics: %+v", response)
	}
	if repository.called != "super_admin" {
		t.Fatalf("repository method = %q, want super_admin", repository.called)
	}
}

func TestGetScopesTenantMetricsFromAuthorizer(t *testing.T) {
	tenantID := uuid.New()
	repository := &dashboardRepository{}
	authorizer := dashboardAuthorizer{
		projectScope: authorization.ProjectScope{TenantID: tenantID},
	}
	service := New(repository, authorizer)

	response, err := service.Get(context.Background(), authdto.Principal{
		Role:     auth.RoleOrganizationAdmin,
		TenantID: uuidPointer(uuid.New()),
	})
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if repository.tenantID != tenantID {
		t.Fatalf("repository tenant = %s, want authorized tenant %s", repository.tenantID, tenantID)
	}
	if response.OrganizationAdmin == nil || response.SuperAdmin != nil {
		t.Fatalf("response does not contain only organization metrics: %+v", response)
	}
}

func TestGetPassesTeamMemberTaskMembershipScope(t *testing.T) {
	tenantID := uuid.New()
	membershipID := uuid.New()
	repository := &dashboardRepository{}
	service := New(repository, dashboardAuthorizer{
		taskScope: authorization.TaskScope{TenantID: tenantID, MembershipID: &membershipID},
	})

	response, err := service.Get(context.Background(), authdto.Principal{Role: auth.RoleTeamMember})
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if repository.taskScope.TenantID != tenantID || repository.taskScope.MembershipID == nil ||
		*repository.taskScope.MembershipID != membershipID {
		t.Fatalf("repository task scope = %+v, want authorized membership scope", repository.taskScope)
	}
	if response.TeamMember == nil || response.OrganizationAdmin != nil {
		t.Fatalf("response does not contain only Team Member metrics: %+v", response)
	}
}

func TestGetPassesProjectManagerScopesToRepository(t *testing.T) {
	tenantID := uuid.New()
	managerID := uuid.New()
	repository := &dashboardRepository{}
	service := New(repository, dashboardAuthorizer{
		projectScope: authorization.ProjectScope{TenantID: tenantID},
		taskScope:    authorization.TaskScope{TenantID: tenantID},
	})

	response, err := service.Get(context.Background(), authdto.Principal{
		UserID: managerID,
		Role:   auth.RoleProjectManager,
	})
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if repository.managerID != managerID ||
		repository.projectScope.TenantID != tenantID ||
		repository.taskScope.TenantID != tenantID {
		t.Fatalf(
			"repository manager = %s, scopes = project %+v, task %+v; want manager %s and authorized tenant %s",
			repository.managerID,
			repository.projectScope,
			repository.taskScope,
			managerID,
			tenantID,
		)
	}
	if response.ProjectManager == nil || response.SuperAdmin != nil {
		t.Fatalf("response does not contain only Project Manager metrics: %+v", response)
	}
}

func TestGetRejectsUnsupportedRoleAndPreservesAuthorizationErrors(t *testing.T) {
	repository := &dashboardRepository{}
	service := New(repository, dashboardAuthorizer{err: auth.ErrForbidden})

	if _, err := service.Get(context.Background(), authdto.Principal{Role: "UNKNOWN"}); err != auth.ErrForbidden {
		t.Fatalf("unsupported role error = %v, want forbidden", err)
	}
	if repository.called != "" {
		t.Fatalf("unsupported role queried repository method %q", repository.called)
	}
	if _, err := service.Get(context.Background(), authdto.Principal{Role: auth.RoleOrganizationAdmin}); err != auth.ErrForbidden {
		t.Fatalf("authorization error = %v, want forbidden", err)
	}
}

func TestGetWrapsRepositoryFailuresAsInternal(t *testing.T) {
	repository := &dashboardRepository{err: errors.New("database detail")}
	service := New(repository, dashboardAuthorizer{})

	_, err := service.Get(context.Background(), authdto.Principal{Role: auth.RoleSuperAdmin})
	if err == nil || err == repository.err {
		t.Fatalf("Get() error = %v, want wrapped internal error", err)
	}
	var authError *auth.Error
	if !errors.As(err, &authError) || authError.Status != auth.ErrInternal.Status {
		t.Fatalf("Get() error = %v, want generic internal API error", err)
	}
}

func uuidPointer(value uuid.UUID) *uuid.UUID {
	return &value
}
