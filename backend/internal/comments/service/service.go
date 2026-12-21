package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"projectsphere/backend/internal/auth"
	authdto "projectsphere/backend/internal/auth/dto"
	"projectsphere/backend/internal/comments/dto"
	"projectsphere/backend/internal/comments/repository"
)

type Repository interface {
	ListComments(context.Context, uuid.UUID, uuid.UUID) ([]*repository.CommentRecord, error)
	CreateComment(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, string) (*repository.CommentRecord, error)
}

type Authorizer interface {
	CanAccessTask(context.Context, authdto.Principal, uuid.UUID) error
}

type Service struct {
	repository Repository
	authorizer Authorizer
}

func New(repository Repository, authorizer Authorizer) *Service {
	return &Service{repository: repository, authorizer: authorizer}
}

func (s *Service) ListComments(
	ctx context.Context,
	principal authdto.Principal,
	taskID uuid.UUID,
) (dto.CommentListResponse, error) {
	tenantID, err := authorizeTask(ctx, s.authorizer, principal, taskID)
	if err != nil {
		return dto.CommentListResponse{}, err
	}
	records, err := s.repository.ListComments(ctx, tenantID, taskID)
	if err != nil {
		return dto.CommentListResponse{}, publicOrInternal(err)
	}
	response := dto.CommentListResponse{Comments: make([]dto.CommentResponse, 0, len(records))}
	for _, record := range records {
		item, err := commentResponse(record)
		if err != nil {
			return dto.CommentListResponse{}, auth.Internal(err)
		}
		response.Comments = append(response.Comments, item)
	}
	return response, nil
}

func (s *Service) CreateComment(
	ctx context.Context,
	principal authdto.Principal,
	taskID uuid.UUID,
	request dto.CreateCommentRequest,
) (dto.CommentResponse, error) {
	if err := request.Validate(); err != nil {
		return dto.CommentResponse{}, auth.ErrInvalidRequest
	}
	tenantID, err := authorizeTask(ctx, s.authorizer, principal, taskID)
	if err != nil {
		return dto.CommentResponse{}, err
	}
	record, err := s.repository.CreateComment(
		ctx,
		tenantID,
		principal.UserID,
		taskID,
		strings.TrimSpace(request.Content),
	)
	if err != nil {
		return dto.CommentResponse{}, publicOrInternal(err)
	}
	response, err := commentResponse(record)
	if err != nil {
		return dto.CommentResponse{}, auth.Internal(err)
	}
	return response, nil
}

func authorizeTask(
	ctx context.Context,
	authorizer Authorizer,
	principal authdto.Principal,
	taskID uuid.UUID,
) (uuid.UUID, error) {
	if !auth.IsTenantRole(principal.Role) || principal.TenantID == nil || principal.UserID == uuid.Nil {
		return uuid.Nil, auth.ErrForbidden
	}
	if err := authorizer.CanAccessTask(ctx, principal, taskID); err != nil {
		return uuid.Nil, err
	}
	return *principal.TenantID, nil
}

func commentResponse(record *repository.CommentRecord) (dto.CommentResponse, error) {
	if record == nil || record.Comment == nil || record.Author == nil {
		return dto.CommentResponse{}, errors.New("comment record is missing its comment or author")
	}
	return dto.CommentResponse{
		ID:      record.Comment.ID,
		TaskID:  record.Comment.TaskID,
		Content: record.Comment.Content,
		Author: dto.CommentAuthor{
			ID:    record.Author.ID,
			Name:  record.Author.Name,
			Email: record.Author.Email,
		},
		CreatedAt: record.Comment.CreatedAt,
	}, nil
}

func publicOrInternal(err error) error {
	var authError *auth.Error
	if errors.As(err, &authError) {
		return err
	}
	return auth.Internal(fmt.Errorf("handle task comment: %w", err))
}
