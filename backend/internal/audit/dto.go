package audit

import (
	"time"

	"github.com/google/uuid"
)

type AuditLogResponse struct {
	ID              uuid.UUID  `json:"id"`
	Action          string     `json:"action"`
	EntityType      string     `json:"entity_type"`
	EntityID        uuid.UUID  `json:"entity_id"`
	TenantID        *uuid.UUID `json:"tenant_id,omitempty"`
	ActorUserID     *uuid.UUID `json:"actor_user_id,omitempty"`
	ActorMembership *uuid.UUID `json:"actor_membership_id,omitempty"`
	ActorName       string     `json:"actor_name"`
	CreatedAt       time.Time  `json:"created_at"`
}

type AuditLogListResponse struct {
	Logs     []AuditLogResponse `json:"logs"`
	Page     int                `json:"page"`
	PageSize int                `json:"page_size"`
	Total    int                `json:"total"`
}
