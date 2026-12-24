package service

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"projectsphere/backend/ent"
	"projectsphere/backend/internal/auth"
	"projectsphere/backend/internal/auth/authorization"
	authdto "projectsphere/backend/internal/auth/dto"
	"projectsphere/backend/internal/projects/dto"
	"projectsphere/backend/internal/projects/repository"
)

type fakeProjectRepository struct {
	createCalls         int
	createTenantID      uuid.UUID
	createUserID        uuid.UUID
	createManagerUserID *uuid.UUID
	createStatus        string
	createPriority      string
	listScope           authorization.ProjectScope
	listFilters         repository.ProjectFilters
	getCalls            int
	addMemberCalls      int
	eligibleTenant      uuid.UUID
	eligibleCalls       int
}

func (r *fakeProjectRepository) CreateProject(
	_ context.Context,
	tenantID uuid.UUID,
	userID uuid.UUID,
	managerUserID *uuid.UUID,
	_ string,
	_ string,
	status string,
	priority string,
	_ *time.Time,
	_ *time.Time,
) (*repository.ProjectRecord, error) {
	r.createCalls++
	r.createTenantID = tenantID
	r.createUserID = userID
	r.createManagerUserID = managerUserID
	r.createStatus = status
	r.createPriority = priority
	return &repository.ProjectRecord{Project: &ent.Project{
		ID: uuid.New(), TenantID: tenantID, Name: "Project", Status: "PLANNED", Priority: "MEDIUM",
	}}, nil
}

func (r *fakeProjectRepository) ListProjects(
	_ context.Context,
	scope authorization.ProjectScope,
	filters repository.ProjectFilters,
) ([]*repository.ProjectRecord, int, error) {
	r.listScope = scope
	r.listFilters = filters
	return []*repository.ProjectRecord{{Project: &ent.Project{
		ID: uuid.New(), TenantID: scope.TenantID, Name: "Visible project", Status: "ACTIVE",
	}}}, 1, nil
}

func (r *fakeProjectRepository) GetProject(
	_ context.Context,
	tenantID uuid.UUID,
	projectID uuid.UUID,
) (*repository.ProjectRecord, error) {
	r.getCalls++
	return &repository.ProjectRecord{Project: &ent.Project{
		ID: projectID, TenantID: tenantID, Name: "Project", Status: "ACTIVE",
	}}, nil
}

func (*fakeProjectRepository) UpdateProject(
	context.Context,
	uuid.UUID,
	uuid.UUID,
	string,
	string,
	string,
	string,
	*time.Time,
	*time.Time,
) (*repository.ProjectRecord, error) {
	return nil, nil
}

func (*fakeProjectRepository) ArchiveProject(context.Context, uuid.UUID, uuid.UUID) error {
	return nil
}

func (*fakeProjectRepository) ListMembers(
	context.Context,
	uuid.UUID,
	uuid.UUID,
	int,
	int,
) ([]*repository.ProjectMemberRecord, int, error) {
	return nil, 0, nil
}

func (r *fakeProjectRepository) ListEligibleMembers(
	_ context.Context,
	tenantID uuid.UUID,
	_ uuid.UUID,
	_ repository.EligibleMemberFilters,
) ([]*repository.EligibleMemberRecord, int, error) {
	r.eligibleCalls++
	r.eligibleTenant = tenantID
	return []*repository.EligibleMemberRecord{{
		User:     &ent.User{ID: uuid.New(), Name: "Eligible User", Email: "eligible@example.com"},
		RoleCode: auth.RoleTeamMember,
	}}, 1, nil
}

func (r *fakeProjectRepository) AddMember(
	context.Context,
	uuid.UUID,
	uuid.UUID,
	uuid.UUID,
) (*repository.ProjectMemberRecord, error) {
	r.addMemberCalls++
	return nil, nil
}

func (*fakeProjectRepository) RemoveMember(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) error {
	return nil
}

type fakeProjectAuthorizer struct {
	scope       authorization.ProjectScope
	accessError error
}

func (a fakeProjectAuthorizer) ProjectScopeFor(context.Context, authdto.Principal) (authorization.ProjectScope, error) {
	return a.scope, nil
}

func (a fakeProjectAuthorizer) CanAccessProject(context.Context, authdto.Principal, uuid.UUID) error {
	return a.accessError
}

func TestCreateProjectUsesAuthenticatedTenantAndCreator(t *testing.T) {
	repo := &fakeProjectRepository{}
	tenantID := uuid.New()
	userID := uuid.New()
	service := New(repo, fakeProjectAuthorizer{scope: authorization.ProjectScope{TenantID: tenantID}})
	response, err := service.CreateProject(context.Background(), authdto.Principal{
		UserID: userID, Role: auth.RoleProjectManager, TenantID: &tenantID,
	}, dto.CreateProjectRequest{Name: "  Project  "})
	if err != nil {
		t.Fatalf("CreateProject() error = %v", err)
	}
	if repo.createTenantID != tenantID || repo.createUserID != userID {
		t.Fatal("project creation did not use tenant and creator from the authenticated principal")
	}
	if repo.createStatus != dto.StatusPlanned {
		t.Fatalf("default project status = %q, want %q", repo.createStatus, dto.StatusPlanned)
	}
	if repo.createPriority != dto.PriorityMedium {
		t.Fatalf("default project priority = %q, want %q", repo.createPriority, dto.PriorityMedium)
	}
	if response.TenantID != tenantID {
		t.Fatalf("response tenant = %s, want %s", response.TenantID, tenantID)
	}

	selectedManagerID := uuid.New()
	_, err = service.CreateProject(context.Background(), authdto.Principal{
		UserID: userID, Role: auth.RoleProjectManager, TenantID: &tenantID,
	}, dto.CreateProjectRequest{Name: "Cannot choose another manager", ProjectManagerID: &selectedManagerID})
	if err != auth.ErrInvalidRequest {
		t.Fatalf("Project Manager choosing another manager error = %v, want invalid request", err)
	}
}

func TestOrganizationAdminMustChooseProjectManager(t *testing.T) {
	repo := &fakeProjectRepository{}
	tenantID := uuid.New()
	managerUserID := uuid.New()
	service := New(repo, fakeProjectAuthorizer{scope: authorization.ProjectScope{TenantID: tenantID}})
	principal := authdto.Principal{
		UserID: uuid.New(), Role: auth.RoleOrganizationAdmin, TenantID: &tenantID,
	}

	_, err := service.CreateProject(context.Background(), principal, dto.CreateProjectRequest{Name: "Missing manager"})
	if err != auth.ErrInvalidRequest {
		t.Fatalf("CreateProject() error = %v, want invalid request when manager is missing", err)
	}
	if repo.createCalls != 0 {
		t.Fatal("repository was called before an Organization Admin selected a Project Manager")
	}

	_, err = service.CreateProject(context.Background(), principal, dto.CreateProjectRequest{
		Name: "Selected manager", ProjectManagerID: &managerUserID,
	})
	if err != nil {
		t.Fatalf("CreateProject() with selected manager error = %v", err)
	}
	if repo.createManagerUserID == nil || *repo.createManagerUserID != managerUserID {
		t.Fatal("project creation did not pass the selected manager to the repository")
	}
}

func TestTeamMemberCannotCreateProject(t *testing.T) {
	repo := &fakeProjectRepository{}
	tenantID := uuid.New()
	service := New(repo, fakeProjectAuthorizer{scope: authorization.ProjectScope{TenantID: tenantID}})
	_, err := service.CreateProject(context.Background(), authdto.Principal{
		UserID: uuid.New(), Role: auth.RoleTeamMember, TenantID: &tenantID,
	}, dto.CreateProjectRequest{Name: "Forbidden"})
	if err != auth.ErrForbidden {
		t.Fatalf("CreateProject() error = %v, want forbidden", err)
	}
	if repo.createCalls != 0 {
		t.Fatal("repository was called for a Team Member project creation")
	}
}

func TestProjectManagementRoleMatrix(t *testing.T) {
	tenantID := uuid.New()
	tests := []struct {
		name       string
		role       string
		withTenant bool
		canManage  bool
	}{
		{name: "super admin is platform scoped", role: auth.RoleSuperAdmin, withTenant: true},
		{name: "organization admin", role: auth.RoleOrganizationAdmin, withTenant: true, canManage: true},
		{name: "project manager", role: auth.RoleProjectManager, withTenant: true, canManage: true},
		{name: "team member", role: auth.RoleTeamMember, withTenant: true},
		{name: "missing tenant", role: auth.RoleOrganizationAdmin},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			principal := authdto.Principal{Role: test.role}
			if test.withTenant {
				principal.TenantID = &tenantID
			}
			err := canManageProjects(principal)
			if (err == nil) != test.canManage {
				t.Fatalf("canManageProjects() error = %v, canManage = %t", err, test.canManage)
			}
		})
	}
}

func TestTeamMemberProjectListUsesMembershipScope(t *testing.T) {
	repo := &fakeProjectRepository{}
	tenantID := uuid.New()
	membershipID := uuid.New()
	service := New(repo, fakeProjectAuthorizer{scope: authorization.ProjectScope{
		TenantID: tenantID, MembershipID: &membershipID,
	}})
	response, err := service.ListProjects(context.Background(), authdto.Principal{
		UserID: uuid.New(), Role: auth.RoleTeamMember, TenantID: &tenantID,
	}, dto.ProjectListQuery{Priority: dto.PriorityHigh})
	if err != nil {
		t.Fatalf("ListProjects() error = %v", err)
	}
	if repo.listScope.TenantID != tenantID || repo.listScope.MembershipID == nil ||
		*repo.listScope.MembershipID != membershipID {
		t.Fatal("Team Member project listing was not scoped to the authenticated membership")
	}
	if repo.listFilters.Priority != dto.PriorityHigh {
		t.Fatalf("project priority filter = %q, want %q", repo.listFilters.Priority, dto.PriorityHigh)
	}
	if len(response.Projects) != 1 {
		t.Fatalf("listed %d projects, want 1", len(response.Projects))
	}
}

func TestProjectManagerProjectListUsesMembershipScope(t *testing.T) {
	repo := &fakeProjectRepository{}
	tenantID := uuid.New()
	membershipID := uuid.New()
	service := New(repo, fakeProjectAuthorizer{scope: authorization.ProjectScope{
		TenantID: tenantID, MembershipID: &membershipID,
	}})

	_, err := service.ListProjects(context.Background(), authdto.Principal{
		UserID: uuid.New(), Role: auth.RoleProjectManager, TenantID: &tenantID,
	}, dto.ProjectListQuery{})
	if err != nil {
		t.Fatalf("ListProjects() error = %v", err)
	}
	if repo.listScope.TenantID != tenantID || repo.listScope.MembershipID == nil ||
		*repo.listScope.MembershipID != membershipID {
		t.Fatal("Project Manager project listing was not scoped to the authenticated membership")
	}
}

func TestCrossTenantProjectAccessStopsBeforeRepository(t *testing.T) {
	repo := &fakeProjectRepository{}
	tenantID := uuid.New()
	service := New(repo, fakeProjectAuthorizer{accessError: auth.ErrNotFound})
	_, err := service.GetProject(context.Background(), authdto.Principal{
		UserID: uuid.New(), Role: auth.RoleProjectManager, TenantID: &tenantID,
	}, uuid.New())
	if err != auth.ErrNotFound {
		t.Fatalf("GetProject() error = %v, want not found", err)
	}
	if repo.getCalls != 0 {
		t.Fatal("repository was called after cross-tenant access was denied")
	}
}

func TestTeamMemberCannotManageProjectMembers(t *testing.T) {
	repo := &fakeProjectRepository{}
	tenantID := uuid.New()
	service := New(repo, fakeProjectAuthorizer{})
	_, err := service.AddMember(context.Background(), authdto.Principal{
		UserID: uuid.New(), Role: auth.RoleTeamMember, TenantID: &tenantID,
	}, uuid.New(), dto.AddProjectMemberRequest{UserID: uuid.New()})
	if err != auth.ErrForbidden {
		t.Fatalf("AddMember() error = %v, want forbidden", err)
	}

	if repo.addMemberCalls != 0 {
		t.Fatal("repository was called for a Team Member member-management request")
	}
}

func TestProjectManagerListsEligibleUsersFromAuthenticatedTenant(t *testing.T) {
	repo := &fakeProjectRepository{}
	tenantID := uuid.New()
	service := New(repo, fakeProjectAuthorizer{})
	response, err := service.ListEligibleMembers(context.Background(), authdto.Principal{
		UserID: uuid.New(), Role: auth.RoleProjectManager, TenantID: &tenantID,
	}, uuid.New(), dto.EligibleMembersQuery{Search: "team", Page: 2, PageSize: 10})
	if err != nil {
		t.Fatalf("ListEligibleMembers() error = %v", err)
	}
	if repo.eligibleCalls != 1 || repo.eligibleTenant != tenantID {
		t.Fatalf("eligible member query used tenant %s, want authenticated tenant %s", repo.eligibleTenant, tenantID)
	}
	if len(response.Users) != 1 || response.Users[0].RoleCode != auth.RoleTeamMember {
		t.Fatalf("eligible members = %+v, want one Team Member", response.Users)
	}
}

func TestTeamMemberCannotListEligibleProjectMembers(t *testing.T) {
	repo := &fakeProjectRepository{}
	tenantID := uuid.New()
	service := New(repo, fakeProjectAuthorizer{})
	_, err := service.ListEligibleMembers(context.Background(), authdto.Principal{
		UserID: uuid.New(), Role: auth.RoleTeamMember, TenantID: &tenantID,
	}, uuid.New(), dto.EligibleMembersQuery{})
	if err != auth.ErrForbidden {
		t.Fatalf("ListEligibleMembers() error = %v, want forbidden", err)
	}
	if repo.eligibleCalls != 0 {
		t.Fatal("repository was called for a Team Member eligible-user request")
	}
}
