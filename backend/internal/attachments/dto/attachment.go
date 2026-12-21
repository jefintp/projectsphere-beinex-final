package dto

import (
	"time"

	"github.com/google/uuid"
)

type UploaderResponse struct {
	ID    uuid.UUID `json:"id"`
	Name  string    `json:"name"`
	Email string    `json:"email"`
}

type AttachmentResponse struct {
	ID               uuid.UUID        `json:"id"`
	TaskID           uuid.UUID        `json:"task_id"`
	OriginalFilename string           `json:"original_filename"`
	ContentType      string           `json:"content_type"`
	SizeBytes        int64            `json:"size_bytes"`
	UploadedBy       UploaderResponse `json:"uploaded_by"`
	CreatedAt        time.Time        `json:"created_at"`
}

type AttachmentListResponse struct {
	Attachments []AttachmentResponse `json:"attachments"`
}
