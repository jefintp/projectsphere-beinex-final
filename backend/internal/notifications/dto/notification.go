package dto

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

const (
	DefaultPageSize = 20
	MaxPageSize     = 100
	MaxPageNumber   = 1000000
)

type ListQuery struct {
	Page     int
	PageSize int
}

func (q ListQuery) Validate() error {
	if q.Page < 1 || q.Page > MaxPageNumber || q.PageSize < 1 || q.PageSize > MaxPageSize {
		return errors.New("page or page_size is outside the permitted range")
	}
	return nil
}

type NotificationResponse struct {
	ID        uuid.UUID  `json:"id"`
	EventType string     `json:"event_type"`
	Message   string     `json:"message"`
	IsRead    bool       `json:"is_read"`
	TaskID    *uuid.UUID `json:"task_id,omitempty"`
	ProjectID *uuid.UUID `json:"project_id,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type ListResponse struct {
	Notifications []NotificationResponse `json:"notifications"`
	UnreadCount   int                    `json:"unread_count"`
	Page          int                    `json:"page"`
	PageSize      int                    `json:"page_size"`
	Total         int                    `json:"total"`
}

type MarkAllReadResponse struct {
	UpdatedCount int `json:"updated_count"`
}
