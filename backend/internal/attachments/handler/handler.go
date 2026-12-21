package handler

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"mime/multipart"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"projectsphere/backend/internal/attachments/dto"
	"projectsphere/backend/internal/attachments/service"
	"projectsphere/backend/internal/auth"
	authdto "projectsphere/backend/internal/auth/dto"
	"projectsphere/backend/internal/auth/middleware"
	"projectsphere/backend/internal/auth/transport"
)

type AttachmentService interface {
	ListAttachments(context.Context, authdto.Principal, uuid.UUID) (dto.AttachmentListResponse, error)
	UploadAttachment(
		context.Context,
		authdto.Principal,
		uuid.UUID,
		string,
		io.Reader,
	) (dto.AttachmentResponse, error)
	DownloadAttachment(
		context.Context,
		authdto.Principal,
		uuid.UUID,
		uuid.UUID,
	) (service.Download, error)
}

type Handler struct {
	service         AttachmentService
	maxUploadBytes  int64
	maxRequestBytes int64
}

func New(service AttachmentService, maxUploadBytes int64) *Handler {
	return &Handler{
		service:         service,
		maxUploadBytes:  maxUploadBytes,
		maxRequestBytes: maxUploadBytes + (1 << 20),
	}
}

func (h *Handler) ListAttachments(c *gin.Context) {
	taskID, ok := requestedTaskID(c)
	if !ok {
		return
	}
	principal, ok := authenticatedPrincipal(c)
	if !ok {
		return
	}
	attachments, err := h.service.ListAttachments(c.Request.Context(), principal, taskID)
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, attachments)
}

func (h *Handler) UploadAttachment(c *gin.Context) {
	taskID, ok := requestedTaskID(c)
	if !ok {
		return
	}
	principal, ok := authenticatedPrincipal(c)
	if !ok {
		return
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, h.maxRequestBytes)
	if err := c.Request.ParseMultipartForm(1 << 20); err != nil {
		cleanupErr := removeMultipartForm(c.Request.MultipartForm)
		if cleanupErr != nil {
			transport.WriteError(c, auth.Internal(fmt.Errorf("clean up invalid multipart request: %w", cleanupErr)))
			return
		}
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			transport.WriteError(c, auth.ErrPayloadTooLarge)
		} else {
			transport.WriteError(c, auth.ErrInvalidRequest)
		}
		return
	}

	form := c.Request.MultipartForm
	if form == nil || len(form.File) != 1 || len(form.File["file"]) != 1 || len(form.Value) != 0 {
		if err := removeMultipartForm(form); err != nil {
			transport.WriteError(c, auth.Internal(fmt.Errorf("clean up invalid multipart request: %w", err)))
			return
		}
		transport.WriteError(c, auth.ErrInvalidRequest)
		return
	}
	header := form.File["file"][0]
	if header.Size > h.maxUploadBytes {
		if err := removeMultipartForm(form); err != nil {
			transport.WriteError(c, auth.Internal(fmt.Errorf("clean up oversized upload: %w", err)))
			return
		}
		transport.WriteError(c, auth.ErrPayloadTooLarge)
		return
	}
	file, err := header.Open()
	if err != nil {
		if cleanupErr := removeMultipartForm(form); cleanupErr != nil {
			err = errors.Join(err, fmt.Errorf("clean up unreadable upload: %w", cleanupErr))
		}
		transport.WriteError(c, auth.Internal(fmt.Errorf("open multipart upload: %w", err)))
		return
	}

	attachment, uploadErr := h.service.UploadAttachment(
		c.Request.Context(),
		principal,
		taskID,
		header.Filename,
		file,
	)
	closeErr := file.Close()
	removeErr := removeMultipartForm(form)
	cleanupErr := errors.Join(closeErr, wrapIfNotNil("remove multipart temporary files", removeErr))
	if cleanupErr != nil {
		slog.Error("clean up multipart attachment upload", "error", cleanupErr)
		if uploadErr != nil {
			transport.WriteError(c, auth.Internal(errors.Join(uploadErr, cleanupErr)))
			return
		}
	}
	if uploadErr != nil {
		transport.WriteError(c, uploadErr)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"attachment": attachment})
}

func (h *Handler) DownloadAttachment(c *gin.Context) {
	taskID, ok := requestedTaskID(c)
	if !ok {
		return
	}
	attachmentID, err := uuid.Parse(c.Param("attachmentID"))
	if err != nil {
		transport.WriteError(c, auth.ErrNotFound)
		return
	}
	principal, ok := authenticatedPrincipal(c)
	if !ok {
		return
	}
	download, err := h.service.DownloadAttachment(c.Request.Context(), principal, taskID, attachmentID)
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	defer func() {
		if err := download.Content.Close(); err != nil {
			slog.Warn("close downloaded attachment stream", "error", err)
		}
	}()

	disposition := mime.FormatMediaType(
		"attachment",
		map[string]string{"filename": download.Attachment.OriginalFilename},
	)
	c.Header("Content-Disposition", disposition)
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "private, no-store")
	c.DataFromReader(
		http.StatusOK,
		download.Attachment.SizeBytes,
		download.Attachment.ContentType,
		download.Content,
		nil,
	)
}

func authenticatedPrincipal(c *gin.Context) (authdto.Principal, bool) {
	principal, ok := middleware.Principal(c)
	if !ok {
		transport.WriteError(c, auth.ErrUnauthorized)
	}
	return principal, ok
}

func requestedTaskID(c *gin.Context) (uuid.UUID, bool) {
	taskID, err := uuid.Parse(c.Param("taskID"))
	if err != nil {
		transport.WriteError(c, auth.ErrNotFound)
		return uuid.Nil, false
	}
	return taskID, true
}

func removeMultipartForm(form *multipart.Form) error {
	if form == nil {
		return nil
	}
	if err := form.RemoveAll(); err != nil {
		return fmt.Errorf("remove multipart temporary files: %w", err)
	}
	return nil
}

func wrapIfNotNil(message string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", message, err)
}
