package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"projectsphere/backend/internal/auth"
	"projectsphere/backend/internal/auth/authorization"
	authdto "projectsphere/backend/internal/auth/dto"
	"projectsphere/backend/internal/dashboard/dto"
)

type Repository interface {
	SuperAdminSummary(context.Context) (dto.SuperAdminMetrics, error)
	OrganizationAdminSummary(context.Context, uuid.UUID) (dto.OrganizationAdminMetrics, error)
	ProjectManagerSummary(
		context.Context,
		uuid.UUID,
		authorization.ProjectScope,
		authorization.TaskScope,
	) (dto.ProjectManagerMetrics, error)
	TeamMemberSummary(context.Context, authorization.TaskScope) (dto.TeamMemberMetrics, error)
}

type Authorizer interface {
	ProjectScopeFor(context.Context, authdto.Principal) (authorization.ProjectScope, error)
	TaskScopeFor(context.Context, authdto.Principal) (authorization.TaskScope, error)
}

type Service struct {
	repository Repository
	authorizer Authorizer
}

func New(repository Repository, authorizer Authorizer) *Service {
	return &Service{repository: repository, authorizer: authorizer}
}

func (s *Service) Get(ctx context.Context, principal authdto.Principal) (dto.Response, error) {
	switch principal.Role {
	case auth.RoleSuperAdmin:
		metrics, err := s.repository.SuperAdminSummary(ctx)
		if err != nil {
			return dto.Response{}, auth.Internal(err)
		}
		return dto.Response{Role: principal.Role, SuperAdmin: &metrics}, nil
	case auth.RoleOrganizationAdmin:
		scope, err := s.authorizer.ProjectScopeFor(ctx, principal)
		if err != nil {
			return dto.Response{}, publicOrInternal(err)
		}
		metrics, err := s.repository.OrganizationAdminSummary(ctx, scope.TenantID)
		if err != nil {
			return dto.Response{}, auth.Internal(err)
		}
		return dto.Response{Role: principal.Role, OrganizationAdmin: &metrics}, nil
	case auth.RoleProjectManager:
		projectScope, err := s.authorizer.ProjectScopeFor(ctx, principal)
		if err != nil {
			return dto.Response{}, publicOrInternal(err)
		}
		taskScope, err := s.authorizer.TaskScopeFor(ctx, principal)
		if err != nil {
			return dto.Response{}, publicOrInternal(err)
		}
		metrics, err := s.repository.ProjectManagerSummary(ctx, principal.UserID, projectScope, taskScope)
		if err != nil {
			return dto.Response{}, auth.Internal(err)
		}
		return dto.Response{Role: principal.Role, ProjectManager: &metrics}, nil
	case auth.RoleTeamMember:
		scope, err := s.authorizer.TaskScopeFor(ctx, principal)
		if err != nil {
			return dto.Response{}, publicOrInternal(err)
		}
		metrics, err := s.repository.TeamMemberSummary(ctx, scope)
		if err != nil {
			return dto.Response{}, auth.Internal(err)
		}
		return dto.Response{Role: principal.Role, TeamMember: &metrics}, nil
	default:
		return dto.Response{}, auth.ErrForbidden
	}
}

func publicOrInternal(err error) error {
	var authError *auth.Error
	if errors.As(err, &authError) {
		return err
	}
	return auth.Internal(err)
}
