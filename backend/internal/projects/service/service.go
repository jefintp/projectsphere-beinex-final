package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	auditrepo "projectsphere/backend/internal/audit"
	"projectsphere/backend/internal/auth"
	"projectsphere/backend/internal/auth/authorization"
	authdto "projectsphere/backend/internal/auth/dto"
	"projectsphere/backend/internal/projects/dto"
	"projectsphere/backend/internal/projects/repository"
)

type Repository interface {
	CreateProject(
		context.Context,
		uuid.UUID,
		uuid.UUID,
		*uuid.UUID,
		string,
		string,
		string,
		string,
		*time.Time,
		*time.Time,
	) (*repository.ProjectRecord, error)
	ListProjects(context.Context, authorization.ProjectScope, repository.ProjectFilters) ([]*repository.ProjectRecord, int, error)
	GetProject(context.Context, uuid.UUID, uuid.UUID) (*repository.ProjectRecord, error)
	UpdateProject(
		context.Context,
		uuid.UUID,
		uuid.UUID,
		string,
		string,
		string,
		string,
		*time.Time,
		*time.Time,
	) (*repository.ProjectRecord, error)
	ArchiveProject(context.Context, uuid.UUID, uuid.UUID) error
	ListMembers(context.Context, uuid.UUID, uuid.UUID, int, int) ([]*repository.ProjectMemberRecord, int, error)
	ListEligibleMembers(
		context.Context,
		uuid.UUID,
		uuid.UUID,
		repository.EligibleMemberFilters,
	) ([]*repository.EligibleMemberRecord, int, error)
	AddMember(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) (*repository.ProjectMemberRecord, error)
	RemoveMember(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) error
}

type Authorizer interface {
	ProjectScopeFor(context.Context, authdto.Principal) (authorization.ProjectScope, error)
	CanAccessProject(context.Context, authdto.Principal, uuid.UUID) error
}

type Service struct {
	repository Repository
	authorizer Authorizer
}

func New(repository Repository, authorizer Authorizer) *Service {
	return &Service{repository: repository, authorizer: authorizer}
}

func (s *Service) CreateProject(
	ctx context.Context,
	principal authdto.Principal,
	request dto.CreateProjectRequest,
) (dto.ProjectResponse, error) {
	if err := request.Validate(); err != nil {
		return dto.ProjectResponse{}, auth.ErrInvalidRequest
	}
	if err := canManageProjects(principal); err != nil {
		return dto.ProjectResponse{}, err
	}
	switch principal.Role {
	case auth.RoleOrganizationAdmin:
		if request.ProjectManagerID == nil {
			return dto.ProjectResponse{}, auth.ErrInvalidRequest
		}
	case auth.RoleProjectManager:
		if request.ProjectManagerID != nil {
			return dto.ProjectResponse{}, auth.ErrInvalidRequest
		}
	}
	scope, err := s.authorizer.ProjectScopeFor(ctx, principal)
	if err != nil {
		return dto.ProjectResponse{}, err
	}
	startDate, err := dto.ParseDate(request.StartDate)
	if err != nil {
		return dto.ProjectResponse{}, auth.ErrInvalidRequest
	}
	endDate, err := dto.ParseDate(request.EndDate)
	if err != nil {
		return dto.ProjectResponse{}, auth.ErrInvalidRequest
	}
	status := request.Status
	if status == "" {
		status = dto.StatusPlanned
	}
	priority := request.Priority
	if priority == "" {
		priority = dto.PriorityMedium
	}
	ctx = auditrepo.WithActor(ctx, principal.UserID)
	record, err := s.repository.CreateProject(
		ctx,
		scope.TenantID,
		principal.UserID,
		request.ProjectManagerID,
		strings.TrimSpace(request.Name),
		strings.TrimSpace(request.Description),
		status,
		priority,
		startDate,
		endDate,
	)
	if err != nil {
		return dto.ProjectResponse{}, publicOrInternal(err)
	}
	return projectResponse(record), nil
}

func (s *Service) ListProjects(
	ctx context.Context,
	principal authdto.Principal,
	query dto.ProjectListQuery,
) (dto.ProjectListResponse, error) {
	query = normalizeProjectListQuery(query)
	if err := query.Validate(); err != nil {
		return dto.ProjectListResponse{}, auth.ErrInvalidRequest
	}
	scope, err := s.authorizer.ProjectScopeFor(ctx, principal)
	if err != nil {
		return dto.ProjectListResponse{}, err
	}
	records, total, err := s.repository.ListProjects(ctx, scope, repository.ProjectFilters{
		Search:    strings.TrimSpace(query.Search),
		Status:    query.Status,
		Priority:  query.Priority,
		SortBy:    query.SortBy,
		SortOrder: query.SortOrder,
		Offset:    (query.Page - 1) * query.PageSize,
		Limit:     query.PageSize,
	})
	if err != nil {
		return dto.ProjectListResponse{}, publicOrInternal(err)
	}
	response := dto.ProjectListResponse{
		Projects: make([]dto.ProjectResponse, 0, len(records)),
		Page:     query.Page,
		PageSize: query.PageSize,
		Total:    total,
	}
	for _, record := range records {
		response.Projects = append(response.Projects, projectResponse(record))
	}
	return response, nil
}

func (s *Service) GetProject(
	ctx context.Context,
	principal authdto.Principal,
	projectID uuid.UUID,
) (dto.ProjectResponse, error) {
	if err := s.authorizer.CanAccessProject(ctx, principal, projectID); err != nil {
		return dto.ProjectResponse{}, err
	}
	tenantID, err := tenantID(principal)
	if err != nil {
		return dto.ProjectResponse{}, err
	}
	record, err := s.repository.GetProject(ctx, tenantID, projectID)
	if err != nil {
		return dto.ProjectResponse{}, publicOrInternal(err)
	}
	return projectResponse(record), nil
}

func (s *Service) UpdateProject(
	ctx context.Context,
	principal authdto.Principal,
	projectID uuid.UUID,
	request dto.UpdateProjectRequest,
) (dto.ProjectResponse, error) {
	if err := request.Validate(); err != nil {
		return dto.ProjectResponse{}, auth.ErrInvalidRequest
	}
	if err := canManageProjects(principal); err != nil {
		return dto.ProjectResponse{}, err
	}
	if err := s.authorizer.CanAccessProject(ctx, principal, projectID); err != nil {
		return dto.ProjectResponse{}, err
	}
	tenantID, err := tenantID(principal)
	if err != nil {
		return dto.ProjectResponse{}, err
	}
	startDate, err := dto.ParseDate(request.StartDate)
	if err != nil {
		return dto.ProjectResponse{}, auth.ErrInvalidRequest
	}
	endDate, err := dto.ParseDate(request.EndDate)
	if err != nil {
		return dto.ProjectResponse{}, auth.ErrInvalidRequest
	}
	ctx = auditrepo.WithActor(ctx, principal.UserID)
	record, err := s.repository.UpdateProject(
		ctx,
		tenantID,
		projectID,
		strings.TrimSpace(request.Name),
		strings.TrimSpace(request.Description),
		request.Status,
		request.Priority,
		startDate,
		endDate,
	)
	if err != nil {
		return dto.ProjectResponse{}, publicOrInternal(err)
	}
	return projectResponse(record), nil
}

func (s *Service) ArchiveProject(
	ctx context.Context,
	principal authdto.Principal,
	projectID uuid.UUID,
) error {
	if err := canManageProjects(principal); err != nil {
		return err
	}
	if err := s.authorizer.CanAccessProject(ctx, principal, projectID); err != nil {
		return err
	}
	tenantID, err := tenantID(principal)
	if err != nil {
		return err
	}
	ctx = auditrepo.WithActor(ctx, principal.UserID)
	if err := s.repository.ArchiveProject(ctx, tenantID, projectID); err != nil {
		return publicOrInternal(err)
	}
	return nil
}

func (s *Service) ListMembers(
	ctx context.Context,
	principal authdto.Principal,
	projectID uuid.UUID,
	page int,
	pageSize int,
) (dto.ProjectMemberListResponse, error) {
	if err := dto.ValidatePagination(page, pageSize); err != nil {
		return dto.ProjectMemberListResponse{}, auth.ErrInvalidRequest
	}
	if err := s.authorizer.CanAccessProject(ctx, principal, projectID); err != nil {
		return dto.ProjectMemberListResponse{}, err
	}
	tenantID, err := tenantID(principal)
	if err != nil {
		return dto.ProjectMemberListResponse{}, err
	}
	records, total, err := s.repository.ListMembers(ctx, tenantID, projectID, (page-1)*pageSize, pageSize)
	if err != nil {
		return dto.ProjectMemberListResponse{}, publicOrInternal(err)
	}
	response := dto.ProjectMemberListResponse{
		Members:  make([]dto.ProjectMemberResponse, 0, len(records)),
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	}
	for _, record := range records {
		response.Members = append(response.Members, projectMemberResponse(record))
	}
	return response, nil
}

func (s *Service) ListEligibleMembers(
	ctx context.Context,
	principal authdto.Principal,
	projectID uuid.UUID,
	query dto.EligibleMembersQuery,
) (dto.EligibleMemberListResponse, error) {
	query = normalizeEligibleMembersQuery(query)
	if err := query.Validate(); err != nil {
		return dto.EligibleMemberListResponse{}, auth.ErrInvalidRequest
	}
	if err := canManageProjects(principal); err != nil {
		return dto.EligibleMemberListResponse{}, err
	}
	if err := s.authorizer.CanAccessProject(ctx, principal, projectID); err != nil {
		return dto.EligibleMemberListResponse{}, err
	}
	tenantID, err := tenantID(principal)
	if err != nil {
		return dto.EligibleMemberListResponse{}, err
	}
	records, total, err := s.repository.ListEligibleMembers(
		ctx,
		tenantID,
		projectID,
		repository.EligibleMemberFilters{
			Search: strings.TrimSpace(query.Search),
			Offset: (query.Page - 1) * query.PageSize,
			Limit:  query.PageSize,
		},
	)
	if err != nil {
		return dto.EligibleMemberListResponse{}, publicOrInternal(err)
	}
	response := dto.EligibleMemberListResponse{
		Users:    make([]dto.EligibleMemberResponse, 0, len(records)),
		Page:     query.Page,
		PageSize: query.PageSize,
		Total:    total,
	}
	for _, record := range records {
		response.Users = append(response.Users, dto.EligibleMemberResponse{
			User: dto.UserSummary{
				ID:    record.User.ID,
				Name:  record.User.Name,
				Email: record.User.Email,
			},
			RoleCode: record.RoleCode,
		})
	}
	return response, nil
}

func (s *Service) AddMember(
	ctx context.Context,
	principal authdto.Principal,
	projectID uuid.UUID,
	request dto.AddProjectMemberRequest,
) (dto.ProjectMemberResponse, error) {
	if err := request.Validate(); err != nil {
		return dto.ProjectMemberResponse{}, auth.ErrInvalidRequest
	}
	if err := canManageProjects(principal); err != nil {
		return dto.ProjectMemberResponse{}, err
	}
	if err := s.authorizer.CanAccessProject(ctx, principal, projectID); err != nil {
		return dto.ProjectMemberResponse{}, err
	}
	tenantID, err := tenantID(principal)
	if err != nil {
		return dto.ProjectMemberResponse{}, err
	}
	ctx = auditrepo.WithActor(ctx, principal.UserID)
	record, err := s.repository.AddMember(ctx, tenantID, projectID, request.UserID)
	if err != nil {
		return dto.ProjectMemberResponse{}, publicOrInternal(err)
	}
	return projectMemberResponse(record), nil
}

func (s *Service) RemoveMember(
	ctx context.Context,
	principal authdto.Principal,
	projectID uuid.UUID,
	userID uuid.UUID,
) error {
	if err := canManageProjects(principal); err != nil {
		return err
	}
	if err := s.authorizer.CanAccessProject(ctx, principal, projectID); err != nil {
		return err
	}
	tenantID, err := tenantID(principal)
	if err != nil {
		return err
	}
	ctx = auditrepo.WithActor(ctx, principal.UserID)
	if err := s.repository.RemoveMember(ctx, tenantID, projectID, userID); err != nil {
		return publicOrInternal(err)
	}
	return nil
}

func canManageProjects(principal authdto.Principal) error {
	if (principal.Role != auth.RoleOrganizationAdmin && principal.Role != auth.RoleProjectManager) ||
		principal.TenantID == nil {
		return auth.ErrForbidden
	}
	return nil
}

func tenantID(principal authdto.Principal) (uuid.UUID, error) {
	if !auth.IsTenantRole(principal.Role) || principal.TenantID == nil {
		return uuid.Nil, auth.ErrForbidden
	}
	return *principal.TenantID, nil
}

func projectResponse(record *repository.ProjectRecord) dto.ProjectResponse {
	item := record.Project
	response := dto.ProjectResponse{
		ID:          item.ID,
		TenantID:    item.TenantID,
		Name:        item.Name,
		Description: item.Description,
		Status:      string(item.Status),
		Priority:    string(item.Priority),
		StartDate:   dto.FormatDate(item.StartDate),
		EndDate:     dto.FormatDate(item.EndDate),
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
	}
	if record.Creator != nil {
		response.CreatedBy = &dto.UserSummary{
			ID:    record.Creator.ID,
			Name:  record.Creator.Name,
			Email: record.Creator.Email,
		}
	}
	if len(record.ProjectManagers) > 0 {
		response.ProjectManagers = make([]dto.UserSummary, 0, len(record.ProjectManagers))
		for _, manager := range record.ProjectManagers {
			response.ProjectManagers = append(response.ProjectManagers, dto.UserSummary{
				ID:    manager.ID,
				Name:  manager.Name,
				Email: manager.Email,
			})
		}
	} else if record.Creator != nil && record.CreatorRole == auth.RoleProjectManager {
		response.ProjectManagers = []dto.UserSummary{{
			ID:    record.Creator.ID,
			Name:  record.Creator.Name,
			Email: record.Creator.Email,
		}}
	}
	return response
}

func projectMemberResponse(record *repository.ProjectMemberRecord) dto.ProjectMemberResponse {
	return dto.ProjectMemberResponse{
		ID: record.ProjectMember.ID,
		User: dto.UserSummary{
			ID:    record.User.ID,
			Name:  record.User.Name,
			Email: record.User.Email,
		},
		RoleCode: string(record.RoleCode),
		Status:   string(record.ProjectMember.Status),
		JoinedAt: record.ProjectMember.JoinedAt,
	}
}

func normalizeProjectListQuery(query dto.ProjectListQuery) dto.ProjectListQuery {
	if query.Page == 0 {
		query.Page = 1
	}
	if query.PageSize == 0 {
		query.PageSize = dto.DefaultPageSize
	}
	if query.SortBy == "" {
		query.SortBy = "updated_at"
	}
	if query.SortOrder == "" {
		query.SortOrder = "desc"
	}
	return query
}

func normalizeEligibleMembersQuery(query dto.EligibleMembersQuery) dto.EligibleMembersQuery {
	if query.Page == 0 {
		query.Page = 1
	}
	if query.PageSize == 0 {
		query.PageSize = dto.DefaultPageSize
	}
	return query
}

func publicOrInternal(err error) error {
	var authError *auth.Error
	if errors.As(err, &authError) {
		return err
	}
	return auth.Internal(err)
}
