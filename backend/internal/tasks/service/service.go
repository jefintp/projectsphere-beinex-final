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
	"projectsphere/backend/internal/tasks/dto"
	"projectsphere/backend/internal/tasks/repository"
)

type Repository interface {
	CreateTask(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, *uuid.UUID, string, string, string, *time.Time) (*repository.TaskRecord, error)
	ListTasks(context.Context, authorization.TaskScope, repository.TaskFilters) ([]*repository.TaskRecord, int, error)
	GetTask(context.Context, uuid.UUID, uuid.UUID) (*repository.TaskRecord, error)
	UpdateTask(context.Context, uuid.UUID, uuid.UUID, string, string, string, *time.Time) (*repository.TaskRecord, error)
	DeleteTask(context.Context, uuid.UUID, uuid.UUID) error
	AssignTask(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID) (*repository.TaskRecord, error)
	UpdateTaskStatus(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, string, string, *uuid.UUID) error
}

type Authorizer interface {
	CanAccessProject(context.Context, authdto.Principal, uuid.UUID) error
	CanAccessTask(context.Context, authdto.Principal, uuid.UUID) error
	TaskScopeFor(context.Context, authdto.Principal) (authorization.TaskScope, error)
}

type Service struct {
	repository Repository
	authorizer Authorizer
}

func New(repository Repository, authorizer Authorizer) *Service {
	return &Service{repository: repository, authorizer: authorizer}
}

func (s *Service) CreateTask(
	ctx context.Context,
	principal authdto.Principal,
	request dto.CreateTaskRequest,
) (dto.TaskResponse, error) {
	if err := request.Validate(); err != nil {
		return dto.TaskResponse{}, auth.ErrInvalidRequest
	}
	if err := canManageTasks(principal); err != nil {
		return dto.TaskResponse{}, err
	}
	if err := s.authorizer.CanAccessProject(ctx, principal, request.ProjectID); err != nil {
		return dto.TaskResponse{}, err
	}
	scope, err := s.authorizer.TaskScopeFor(ctx, principal)
	if err != nil {
		return dto.TaskResponse{}, err
	}
	dueDate, err := dto.ParseDate(request.DueDate)
	if err != nil {
		return dto.TaskResponse{}, auth.ErrInvalidRequest
	}
	priority := request.Priority
	if priority == "" {
		priority = dto.PriorityMedium
	}
	ctx = auditrepo.WithActor(ctx, principal.UserID)
	record, err := s.repository.CreateTask(
		ctx,
		scope.TenantID,
		principal.UserID,
		request.ProjectID,
		request.AssignedUserID,
		strings.TrimSpace(request.Title),
		strings.TrimSpace(request.Description),
		priority,
		dueDate,
	)
	if err != nil {
		return dto.TaskResponse{}, publicOrInternal(err)
	}
	return taskResponse(record), nil
}

func (s *Service) ListTasks(
	ctx context.Context,
	principal authdto.Principal,
	query dto.TaskListQuery,
) (dto.TaskListResponse, error) {
	query = normalizeTaskListQuery(query)
	if err := query.Validate(); err != nil {
		return dto.TaskListResponse{}, auth.ErrInvalidRequest
	}
	dueAfter, err := dto.ParseDate(query.DueAfter)
	if err != nil {
		return dto.TaskListResponse{}, auth.ErrInvalidRequest
	}
	dueBefore, err := dto.ParseDate(query.DueBefore)
	if err != nil {
		return dto.TaskListResponse{}, auth.ErrInvalidRequest
	}
	scope, err := s.authorizer.TaskScopeFor(ctx, principal)
	if err != nil {
		return dto.TaskListResponse{}, err
	}
	records, total, err := s.repository.ListTasks(ctx, scope, repository.TaskFilters{
		Search:         strings.TrimSpace(query.Search),
		ProjectID:      query.ProjectID,
		Status:         query.Status,
		Priority:       query.Priority,
		AssignedUserID: query.AssignedUserID,
		DueAfter:       dueAfter,
		DueBefore:      dueBefore,
		SortBy:         query.SortBy,
		SortOrder:      query.SortOrder,
		Offset:         (query.Page - 1) * query.PageSize,
		Limit:          query.PageSize,
	})
	if err != nil {
		return dto.TaskListResponse{}, publicOrInternal(err)
	}
	response := dto.TaskListResponse{
		Tasks:    make([]dto.TaskResponse, 0, len(records)),
		Page:     query.Page,
		PageSize: query.PageSize,
		Total:    total,
	}
	for _, record := range records {
		response.Tasks = append(response.Tasks, taskResponse(record))
	}
	return response, nil
}

func (s *Service) GetTask(
	ctx context.Context,
	principal authdto.Principal,
	taskID uuid.UUID,
) (dto.TaskResponse, error) {
	if err := s.authorizer.CanAccessTask(ctx, principal, taskID); err != nil {
		return dto.TaskResponse{}, err
	}
	tenantID, err := tenantID(principal)
	if err != nil {
		return dto.TaskResponse{}, err
	}
	record, err := s.repository.GetTask(ctx, tenantID, taskID)
	if err != nil {
		return dto.TaskResponse{}, publicOrInternal(err)
	}
	return taskResponse(record), nil
}

func (s *Service) UpdateTask(
	ctx context.Context,
	principal authdto.Principal,
	taskID uuid.UUID,
	request dto.UpdateTaskRequest,
) (dto.TaskResponse, error) {
	if err := request.Validate(); err != nil {
		return dto.TaskResponse{}, auth.ErrInvalidRequest
	}
	if err := canManageTasks(principal); err != nil {
		return dto.TaskResponse{}, err
	}
	if err := s.authorizer.CanAccessTask(ctx, principal, taskID); err != nil {
		return dto.TaskResponse{}, err
	}
	tenantID, err := tenantID(principal)
	if err != nil {
		return dto.TaskResponse{}, err
	}
	dueDate, err := dto.ParseDate(request.DueDate)
	if err != nil {
		return dto.TaskResponse{}, auth.ErrInvalidRequest
	}
	ctx = auditrepo.WithActor(ctx, principal.UserID)
	record, err := s.repository.UpdateTask(
		ctx,
		tenantID,
		taskID,
		strings.TrimSpace(request.Title),
		strings.TrimSpace(request.Description),
		request.Priority,
		dueDate,
	)
	if err != nil {
		return dto.TaskResponse{}, publicOrInternal(err)
	}
	return taskResponse(record), nil
}

func (s *Service) DeleteTask(
	ctx context.Context,
	principal authdto.Principal,
	taskID uuid.UUID,
) error {
	if err := canManageTasks(principal); err != nil {
		return err
	}
	if err := s.authorizer.CanAccessTask(ctx, principal, taskID); err != nil {
		return err
	}
	tenantID, err := tenantID(principal)
	if err != nil {
		return err
	}
	ctx = auditrepo.WithActor(ctx, principal.UserID)
	if err := s.repository.DeleteTask(ctx, tenantID, taskID); err != nil {
		return publicOrInternal(err)
	}
	return nil
}

func (s *Service) AssignTask(
	ctx context.Context,
	principal authdto.Principal,
	taskID uuid.UUID,
	request dto.AssignTaskRequest,
) (dto.TaskResponse, error) {
	if err := request.Validate(); err != nil {
		return dto.TaskResponse{}, auth.ErrInvalidRequest
	}
	if err := canManageTasks(principal); err != nil {
		return dto.TaskResponse{}, err
	}
	if err := s.authorizer.CanAccessTask(ctx, principal, taskID); err != nil {
		return dto.TaskResponse{}, err
	}
	tenantID, err := tenantID(principal)
	if err != nil {
		return dto.TaskResponse{}, err
	}
	ctx = auditrepo.WithActor(ctx, principal.UserID)
	record, err := s.repository.AssignTask(ctx, tenantID, principal.UserID, taskID, request.AssignedUserID)
	if err != nil {
		return dto.TaskResponse{}, publicOrInternal(err)
	}
	return taskResponse(record), nil
}

func (s *Service) UpdateTaskStatus(
	ctx context.Context,
	principal authdto.Principal,
	taskID uuid.UUID,
	request dto.UpdateTaskStatusRequest,
) (dto.TaskResponse, error) {
	if err := request.Validate(); err != nil {
		return dto.TaskResponse{}, auth.ErrInvalidRequest
	}
	if !auth.IsTenantRole(principal.Role) || principal.TenantID == nil {
		return dto.TaskResponse{}, auth.ErrForbidden
	}
	if err := s.authorizer.CanAccessTask(ctx, principal, taskID); err != nil {
		return dto.TaskResponse{}, err
	}
	scope, err := s.authorizer.TaskScopeFor(ctx, principal)
	if err != nil {
		return dto.TaskResponse{}, err
	}
	current, err := s.repository.GetTask(ctx, scope.TenantID, taskID)
	if err != nil {
		return dto.TaskResponse{}, publicOrInternal(err)
	}
	if string(current.Task.Status) == request.Status {
		return taskResponse(current), nil
	}
	var teamMemberID *uuid.UUID
	if principal.Role == auth.RoleTeamMember {
		if scope.MembershipID == nil {
			return dto.TaskResponse{}, auth.ErrForbidden
		}
		if !allowedTeamTransition(string(current.Task.Status), request.Status) {
			return dto.TaskResponse{}, auth.ErrTaskStatusConflict
		}
		teamMemberID = scope.MembershipID
	}
	ctx = auditrepo.WithActor(ctx, principal.UserID)
	if err := s.repository.UpdateTaskStatus(
		ctx,
		scope.TenantID,
		principal.UserID,
		taskID,
		string(current.Task.Status),
		request.Status,
		teamMemberID,
	); err != nil {
		return dto.TaskResponse{}, publicOrInternal(err)
	}
	updated, err := s.repository.GetTask(ctx, scope.TenantID, taskID)
	if err != nil {
		return dto.TaskResponse{}, publicOrInternal(err)
	}
	return taskResponse(updated), nil
}

func canManageTasks(principal authdto.Principal) error {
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

func allowedTeamTransition(current, next string) bool {
	switch current {
	case dto.StatusTodo:
		return next == dto.StatusInProgress
	case dto.StatusInProgress:
		return next == dto.StatusReview
	case dto.StatusReview, dto.StatusBlocked:
		return next == dto.StatusInProgress
	default:
		return false
	}
}

func taskResponse(record *repository.TaskRecord) dto.TaskResponse {
	item := record.Task
	response := dto.TaskResponse{
		ID:             item.ID,
		TenantID:       item.TenantID,
		ProjectID:      item.ProjectID,
		Title:          item.Title,
		Description:    item.Description,
		Status:         string(item.Status),
		Priority:       string(item.Priority),
		DueDate:        dto.FormatDate(item.DueDate),
		AssignedUserID: record.AssigneeID,
		CreatedAt:      item.CreatedAt,
		UpdatedAt:      item.UpdatedAt,
	}
	if record.Assignee != nil {
		response.AssignedUser = &dto.UserSummary{
			ID:    record.Assignee.ID,
			Name:  record.Assignee.Name,
			Email: record.Assignee.Email,
		}
	}
	if record.Creator != nil {
		response.CreatedBy = &dto.UserSummary{
			ID:    record.Creator.ID,
			Name:  record.Creator.Name,
			Email: record.Creator.Email,
		}
	}
	return response
}

func normalizeTaskListQuery(query dto.TaskListQuery) dto.TaskListQuery {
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

func publicOrInternal(err error) error {
	var authError *auth.Error
	if errors.As(err, &authError) {
		return err
	}
	return auth.Internal(err)
}
