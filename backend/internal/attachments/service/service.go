package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
	"projectsphere/backend/internal/attachments/dto"
	"projectsphere/backend/internal/attachments/repository"
	"projectsphere/backend/internal/attachments/storage"
	"projectsphere/backend/internal/auth"
	authdto "projectsphere/backend/internal/auth/dto"
)

type Repository interface {
	ListAttachments(context.Context, uuid.UUID, uuid.UUID) ([]*repository.AttachmentRecord, error)
	CreateAttachment(
		context.Context,
		uuid.UUID,
		uuid.UUID,
		uuid.UUID,
		string,
		string,
		int64,
		string,
	) (*repository.AttachmentRecord, error)
	GetAttachment(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) (*repository.AttachmentRecord, error)
}

type Authorizer interface {
	CanAccessTask(context.Context, authdto.Principal, uuid.UUID) error
}

type Service struct {
	repository          Repository
	authorizer          Authorizer
	storage             storage.Storage
	maxFileSizeBytes    int64
	allowedContentTypes map[string]struct{}
}

type Download struct {
	Attachment dto.AttachmentResponse
	Content    io.ReadCloser
}

func New(
	repository Repository,
	authorizer Authorizer,
	fileStorage storage.Storage,
	maxFileSizeBytes int64,
	allowedContentTypes map[string]struct{},
) *Service {
	return &Service{
		repository:          repository,
		authorizer:          authorizer,
		storage:             fileStorage,
		maxFileSizeBytes:    maxFileSizeBytes,
		allowedContentTypes: allowedContentTypes,
	}
}

func (s *Service) ListAttachments(
	ctx context.Context,
	principal authdto.Principal,
	taskID uuid.UUID,
) (dto.AttachmentListResponse, error) {
	tenantID, err := s.authorizeTask(ctx, principal, taskID)
	if err != nil {
		return dto.AttachmentListResponse{}, err
	}
	records, err := s.repository.ListAttachments(ctx, tenantID, taskID)
	if err != nil {
		return dto.AttachmentListResponse{}, publicOrInternal(err)
	}
	response := dto.AttachmentListResponse{Attachments: make([]dto.AttachmentResponse, 0, len(records))}
	for _, record := range records {
		item, err := attachmentResponse(record)
		if err != nil {
			return dto.AttachmentListResponse{}, auth.Internal(err)
		}
		response.Attachments = append(response.Attachments, item)
	}
	return response, nil
}

func (s *Service) UploadAttachment(
	ctx context.Context,
	principal authdto.Principal,
	taskID uuid.UUID,
	originalFilename string,
	content io.Reader,
) (dto.AttachmentResponse, error) {
	tenantID, err := s.authorizeTask(ctx, principal, taskID)
	if err != nil {
		return dto.AttachmentResponse{}, err
	}
	filename := safeFilename(originalFilename)
	if filename == "" {
		return dto.AttachmentResponse{}, auth.ErrInvalidRequest
	}

	object, err := s.storage.Store(ctx, content, s.maxFileSizeBytes)
	if errors.Is(err, storage.ErrSizeLimit) && !errors.Is(err, storage.ErrCleanupFailure) {
		return dto.AttachmentResponse{}, auth.ErrPayloadTooLarge
	}
	if err != nil {
		return dto.AttachmentResponse{}, auth.Internal(fmt.Errorf("store task attachment: %w", err))
	}
	if object.Size == 0 {
		return dto.AttachmentResponse{}, auth.ErrInvalidRequest
	}
	if _, allowed := s.allowedContentTypes[object.ContentType]; !allowed {
		if err := s.deleteStoredObject(ctx, object.Key); err != nil {
			return dto.AttachmentResponse{}, auth.Internal(fmt.Errorf("remove disallowed attachment: %w", err))
		}
		return dto.AttachmentResponse{}, auth.ErrUnsupportedMediaType
	}

	record, err := s.repository.CreateAttachment(
		ctx,
		tenantID,
		principal.UserID,
		taskID,
		filename,
		object.ContentType,
		object.Size,
		object.Key,
	)
	if err != nil {
		if cleanupErr := s.deleteStoredObject(ctx, object.Key); cleanupErr != nil {
			return dto.AttachmentResponse{}, auth.Internal(errors.Join(
				fmt.Errorf("create attachment metadata: %w", err),
				fmt.Errorf("remove unreferenced attachment object: %w", cleanupErr),
			))
		}
		return dto.AttachmentResponse{}, publicOrInternal(err)
	}
	response, err := attachmentResponse(record)
	if err != nil {
		return dto.AttachmentResponse{}, auth.Internal(err)
	}
	return response, nil
}

func (s *Service) DownloadAttachment(
	ctx context.Context,
	principal authdto.Principal,
	taskID uuid.UUID,
	attachmentID uuid.UUID,
) (Download, error) {
	tenantID, err := s.authorizeTask(ctx, principal, taskID)
	if err != nil {
		return Download{}, err
	}
	record, err := s.repository.GetAttachment(ctx, tenantID, taskID, attachmentID)
	if err != nil {
		return Download{}, publicOrInternal(err)
	}
	response, err := attachmentResponse(record)
	if err != nil {
		return Download{}, auth.Internal(err)
	}
	content, err := s.storage.Open(ctx, record.Attachment.StoragePath)
	if err != nil {
		return Download{}, publicOrInternal(err)
	}
	return Download{Attachment: response, Content: content}, nil
}

func (s *Service) deleteStoredObject(ctx context.Context, key string) error {
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	return s.storage.Delete(cleanupCtx, key)
}

func (s *Service) authorizeTask(
	ctx context.Context,
	principal authdto.Principal,
	taskID uuid.UUID,
) (uuid.UUID, error) {
	if !auth.IsTenantRole(principal.Role) || principal.TenantID == nil || principal.UserID == uuid.Nil {
		return uuid.Nil, auth.ErrForbidden
	}
	if err := s.authorizer.CanAccessTask(ctx, principal, taskID); err != nil {
		return uuid.Nil, err
	}
	return *principal.TenantID, nil
}

func attachmentResponse(record *repository.AttachmentRecord) (dto.AttachmentResponse, error) {
	if record == nil || record.Attachment == nil || record.Uploader == nil {
		return dto.AttachmentResponse{}, errors.New("attachment record is missing its attachment or uploader")
	}
	attachment := record.Attachment
	return dto.AttachmentResponse{
		ID:               attachment.ID,
		TaskID:           attachment.TaskID,
		OriginalFilename: attachment.OriginalFilename,
		ContentType:      attachment.ContentType,
		SizeBytes:        attachment.SizeBytes,
		UploadedBy: dto.UploaderResponse{
			ID:    record.Uploader.ID,
			Name:  record.Uploader.Name,
			Email: record.Uploader.Email,
		},
		CreatedAt: attachment.CreatedAt,
	}, nil
}

func safeFilename(original string) string {
	filename := strings.ReplaceAll(original, "\\", "/")
	filename = path.Base(filename)
	var cleaned strings.Builder
	for _, character := range filename {
		if !unicode.IsControl(character) {
			cleaned.WriteRune(character)
		}
	}
	filename = strings.TrimSpace(cleaned.String())
	if filename == "." || filename == ".." {
		return ""
	}
	var bounded strings.Builder
	for _, character := range filename {
		size := utf8.RuneLen(character)
		if size < 0 || bounded.Len()+size > 255 {
			break
		}
		bounded.WriteRune(character)
	}
	return strings.TrimSpace(bounded.String())
}

func publicOrInternal(err error) error {
	var authError *auth.Error
	if errors.As(err, &authError) {
		return err
	}
	return auth.Internal(fmt.Errorf("handle task attachment: %w", err))
}
