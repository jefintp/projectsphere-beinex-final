package authorization

import (
	"context"
	"fmt"

	"projectsphere/backend/ent"
	"projectsphere/backend/ent/membership"
	"projectsphere/backend/ent/project"
	"projectsphere/backend/ent/projectmember"
	"projectsphere/backend/ent/task"
	"projectsphere/backend/ent/tenant"
	"projectsphere/backend/internal/auth"
	"projectsphere/backend/internal/auth/dto"

	"github.com/google/uuid"
)

type Authorizer struct {
	client *ent.Client
}

type ProjectScope struct {
	TenantID     uuid.UUID
	MembershipID *uuid.UUID
}

type TaskScope struct {
	TenantID                   uuid.UUID
	MembershipID               *uuid.UUID
	ProjectManagerMembershipID *uuid.UUID
}

func New(client *ent.Client) *Authorizer {
	return &Authorizer{client: client}
}

func (a *Authorizer) CanAccessProject(ctx context.Context, principal dto.Principal, projectID uuid.UUID) error {
	query, err := a.ProjectsFor(ctx, principal)
	if err != nil {
		return err
	}
	exists, err := query.Where(project.IDEQ(projectID)).Exist(ctx)
	if err != nil {
		return fmt.Errorf("authorize project access: %w", err)
	}
	if !exists {
		return auth.ErrNotFound
	}
	return nil
}

func (a *Authorizer) CanAccessTask(ctx context.Context, principal dto.Principal, taskID uuid.UUID) error {
	query, err := a.TasksFor(ctx, principal)
	if err != nil {
		return err
	}
	exists, err := query.Where(task.IDEQ(taskID)).Exist(ctx)
	if err != nil {
		return fmt.Errorf("authorize task access: %w", err)
	}
	if !exists {
		return auth.ErrNotFound
	}
	return nil
}

func (a *Authorizer) ProjectsFor(ctx context.Context, principal dto.Principal) (*ent.ProjectQuery, error) {
	scope, err := a.ProjectScopeFor(ctx, principal)
	if err != nil {
		return nil, err
	}
	query := a.client.Project.Query().Where(project.TenantIDEQ(scope.TenantID))
	if scope.MembershipID != nil {
		query = query.Where(project.HasProjectMembersWith(
			projectmember.TenantIDEQ(scope.TenantID),
			projectmember.MembershipIDEQ(*scope.MembershipID),
			projectmember.StatusEQ(projectmember.StatusACTIVE),
		))
	}
	return query, nil
}

func (a *Authorizer) ProjectScopeFor(ctx context.Context, principal dto.Principal) (ProjectScope, error) {
	tenantID, err := tenantContext(principal)
	if err != nil {
		return ProjectScope{}, err
	}
	member, err := a.activeMembership(ctx, principal, tenantID)
	if err != nil {
		return ProjectScope{}, err
	}
	switch principal.Role {
	case auth.RoleOrganizationAdmin:
		return ProjectScope{TenantID: tenantID}, nil
	case auth.RoleProjectManager, auth.RoleTeamMember:
		membershipID := member.ID
		return ProjectScope{TenantID: tenantID, MembershipID: &membershipID}, nil
	default:
		return ProjectScope{}, auth.ErrForbidden
	}
}

func (a *Authorizer) TasksFor(ctx context.Context, principal dto.Principal) (*ent.TaskQuery, error) {
	scope, err := a.TaskScopeFor(ctx, principal)
	if err != nil {
		return nil, err
	}
	query := a.client.Task.Query().Where(
		task.TenantIDEQ(scope.TenantID),
		task.HasProjectWith(project.TenantIDEQ(scope.TenantID)),
	)
	if scope.ProjectManagerMembershipID != nil {
		query = query.Where(task.HasProjectWith(project.HasProjectMembersWith(
			projectmember.TenantIDEQ(scope.TenantID),
			projectmember.MembershipIDEQ(*scope.ProjectManagerMembershipID),
			projectmember.StatusEQ(projectmember.StatusACTIVE),
		)))
	}
	if scope.MembershipID != nil {
		query = query.Where(
			task.AssignedMembershipIDEQ(*scope.MembershipID),
			task.HasProjectWith(project.HasProjectMembersWith(
				projectmember.TenantIDEQ(scope.TenantID),
				projectmember.MembershipIDEQ(*scope.MembershipID),
				projectmember.StatusEQ(projectmember.StatusACTIVE),
			)),
		)
	}
	return query, nil
}

func (a *Authorizer) TaskScopeFor(ctx context.Context, principal dto.Principal) (TaskScope, error) {
	tenantID, err := tenantContext(principal)
	if err != nil {
		return TaskScope{}, err
	}
	member, err := a.activeMembership(ctx, principal, tenantID)
	if err != nil {
		return TaskScope{}, err
	}
	switch principal.Role {
	case auth.RoleOrganizationAdmin:
		return TaskScope{TenantID: tenantID}, nil
	case auth.RoleProjectManager:
		membershipID := member.ID
		return TaskScope{TenantID: tenantID, ProjectManagerMembershipID: &membershipID}, nil
	case auth.RoleTeamMember:
		membershipID := member.ID
		return TaskScope{TenantID: tenantID, MembershipID: &membershipID}, nil
	default:
		return TaskScope{}, auth.ErrForbidden
	}
}

func (a *Authorizer) activeMembership(
	ctx context.Context,
	principal dto.Principal,
	tenantID uuid.UUID,
) (*ent.Membership, error) {
	member, err := a.client.Membership.Query().
		Where(
			membership.UserIDEQ(principal.UserID),
			membership.TenantIDEQ(tenantID),
			membership.StatusEQ(membership.StatusACTIVE),
		).
		WithTenant().
		WithRole().
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, auth.ErrForbidden
	}
	if err != nil {
		return nil, fmt.Errorf("load active tenant membership: %w", err)
	}
	if member.Edges.Tenant == nil ||
		member.Edges.Tenant.Status != tenant.StatusACTIVE ||
		member.Edges.Role == nil ||
		member.Edges.Role.Code != principal.Role {
		return nil, auth.ErrForbidden
	}
	return member, nil
}

func tenantContext(principal dto.Principal) (uuid.UUID, error) {
	if !auth.IsTenantRole(principal.Role) || principal.TenantID == nil {
		return uuid.Nil, auth.ErrForbidden
	}
	return *principal.TenantID, nil
}
