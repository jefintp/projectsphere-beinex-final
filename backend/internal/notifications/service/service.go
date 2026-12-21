package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"projectsphere/backend/ent"
	"projectsphere/backend/internal/auth"
	authdto "projectsphere/backend/internal/auth/dto"
	"projectsphere/backend/internal/notifications/dto"
	"projectsphere/backend/internal/notifications/repository"
)

type Repository interface {
	ListForUser(context.Context, uuid.UUID, uuid.UUID, int, int) ([]*ent.Notification, int, int, error)
	MarkRead(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) (*ent.Notification, error)
	MarkAllRead(context.Context, uuid.UUID, uuid.UUID) (int, error)
}

type Service struct {
	repository Repository
}

func New(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) List(
	ctx context.Context,
	principal authdto.Principal,
	query dto.ListQuery,
) (dto.ListResponse, error) {
	tenantID, err := tenantID(principal)
	if err != nil {
		return dto.ListResponse{}, err
	}
	query = normalizeQuery(query)
	if err := query.Validate(); err != nil {
		return dto.ListResponse{}, auth.ErrInvalidRequest
	}
	items, total, unreadCount, err := s.repository.ListForUser(
		ctx,
		tenantID,
		principal.UserID,
		(query.Page-1)*query.PageSize,
		query.PageSize,
	)
	if err != nil {
		return dto.ListResponse{}, publicOrInternal(err)
	}
	response := dto.ListResponse{
		Notifications: make([]dto.NotificationResponse, 0, len(items)),
		UnreadCount:   unreadCount,
		Page:          query.Page,
		PageSize:      query.PageSize,
		Total:         total,
	}
	for _, item := range items {
		if item == nil {
			return dto.ListResponse{}, auth.Internal(errors.New("notification repository returned a nil record"))
		}
		response.Notifications = append(response.Notifications, notificationResponse(item))
	}
	return response, nil
}

func (s *Service) MarkRead(
	ctx context.Context,
	principal authdto.Principal,
	notificationID uuid.UUID,
) (dto.NotificationResponse, error) {
	tenantID, err := tenantID(principal)
	if err != nil {
		return dto.NotificationResponse{}, err
	}
	if notificationID == uuid.Nil {
		return dto.NotificationResponse{}, auth.ErrInvalidRequest
	}
	item, err := s.repository.MarkRead(ctx, tenantID, principal.UserID, notificationID)
	if err != nil {
		return dto.NotificationResponse{}, publicOrInternal(err)
	}
	if item == nil {
		return dto.NotificationResponse{}, auth.Internal(errors.New("notification repository returned a nil record"))
	}
	return notificationResponse(item), nil
}

func (s *Service) MarkAllRead(
	ctx context.Context,
	principal authdto.Principal,
) (dto.MarkAllReadResponse, error) {
	tenantID, err := tenantID(principal)
	if err != nil {
		return dto.MarkAllReadResponse{}, err
	}
	updated, err := s.repository.MarkAllRead(ctx, tenantID, principal.UserID)
	if err != nil {
		return dto.MarkAllReadResponse{}, publicOrInternal(err)
	}
	return dto.MarkAllReadResponse{UpdatedCount: updated}, nil
}

func tenantID(principal authdto.Principal) (uuid.UUID, error) {
	if !auth.IsTenantRole(principal.Role) || principal.TenantID == nil || principal.UserID == uuid.Nil {
		return uuid.Nil, auth.ErrForbidden
	}
	return *principal.TenantID, nil
}

func normalizeQuery(query dto.ListQuery) dto.ListQuery {
	if query.Page == 0 {
		query.Page = 1
	}
	if query.PageSize == 0 {
		query.PageSize = dto.DefaultPageSize
	}
	return query
}

func notificationResponse(item *ent.Notification) dto.NotificationResponse {
	return dto.NotificationResponse{
		ID:        item.ID,
		EventType: string(item.EventType),
		Message:   item.Message,
		IsRead:    item.IsRead,
		TaskID:    item.TaskID,
		ProjectID: item.ProjectID,
		CreatedAt: item.CreatedAt,
		UpdatedAt: item.UpdatedAt,
	}
}

func publicOrInternal(err error) error {
	var authError *auth.Error
	if errors.As(err, &authError) {
		return err
	}
	return auth.Internal(fmt.Errorf("handle notification request: %w", err))
}

var _ Repository = (*repository.Repository)(nil)
