package dto

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	DefaultPageSize = 20
	MaxPageSize     = 100
	MaxPageNumber   = 1000000
)

const (
	StatusTodo       = "TODO"
	StatusInProgress = "IN_PROGRESS"
	StatusReview     = "REVIEW"
	StatusCompleted  = "COMPLETED"
	StatusBlocked    = "BLOCKED"
)

const (
	PriorityLow    = "LOW"
	PriorityMedium = "MEDIUM"
	PriorityHigh   = "HIGH"
	PriorityUrgent = "URGENT"
)

type CreateTaskRequest struct {
	ProjectID      uuid.UUID  `json:"project_id"`
	Title          string     `json:"title"`
	Description    string     `json:"description"`
	Priority       string     `json:"priority,omitempty"`
	DueDate        *string    `json:"due_date,omitempty"`
	AssignedUserID *uuid.UUID `json:"assigned_user_id,omitempty"`
}

func (r CreateTaskRequest) Validate() error {
	if r.ProjectID == uuid.Nil {
		return errors.New("project_id is required")
	}
	if err := validateTaskDetails(r.Title, r.Description, r.Priority, r.DueDate, true); err != nil {
		return err
	}
	if r.AssignedUserID != nil && *r.AssignedUserID == uuid.Nil {
		return errors.New("assigned_user_id must be a valid user ID")
	}
	return nil
}

type UpdateTaskRequest struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Priority    string  `json:"priority"`
	DueDate     *string `json:"due_date,omitempty"`
}

func (r UpdateTaskRequest) Validate() error {
	return validateTaskDetails(r.Title, r.Description, r.Priority, r.DueDate, false)
}

type AssignTaskRequest struct {
	AssignedUserID uuid.UUID `json:"assigned_user_id"`
}

func (r AssignTaskRequest) Validate() error {
	if r.AssignedUserID == uuid.Nil {
		return errors.New("assigned_user_id is required")
	}
	return nil
}

type UpdateTaskStatusRequest struct {
	Status string `json:"status"`
}

func (r UpdateTaskStatusRequest) Validate() error {
	if !validWritableStatus(r.Status) {
		return errors.New("status is not supported")
	}
	return nil
}

type TaskListQuery struct {
	Search         string
	ProjectID      *uuid.UUID
	Status         string
	Priority       string
	AssignedUserID *uuid.UUID
	DueAfter       *string
	DueBefore      *string
	SortBy         string
	SortOrder      string
	Page           int
	PageSize       int
}

func (q TaskListQuery) Validate() error {
	if len(q.Search) > 100 {
		return errors.New("search must be at most 100 characters")
	}
	if q.ProjectID != nil && *q.ProjectID == uuid.Nil {
		return errors.New("project_id must be a valid ID")
	}
	if q.AssignedUserID != nil && *q.AssignedUserID == uuid.Nil {
		return errors.New("assigned_user_id must be a valid ID")
	}
	if q.Status != "" && !validFilterStatus(q.Status) {
		return errors.New("status is not supported")
	}
	if q.Priority != "" && !validPriority(q.Priority) {
		return errors.New("priority is not supported")
	}
	dueAfter, err := ParseDate(q.DueAfter)
	if err != nil {
		return errors.New("due_after must use YYYY-MM-DD format")
	}
	dueBefore, err := ParseDate(q.DueBefore)
	if err != nil {
		return errors.New("due_before must use YYYY-MM-DD format")
	}
	if dueAfter != nil && dueBefore != nil && dueAfter.After(*dueBefore) {
		return errors.New("due_after cannot be after due_before")
	}
	switch q.SortBy {
	case "title", "created_at", "updated_at", "due_date", "status", "priority":
	default:
		return errors.New("sort_by is not supported")
	}
	if q.SortOrder != "asc" && q.SortOrder != "desc" {
		return errors.New("sort_order must be asc or desc")
	}
	return ValidatePagination(q.Page, q.PageSize)
}

type TaskResponse struct {
	ID             uuid.UUID    `json:"id"`
	TenantID       uuid.UUID    `json:"tenant_id"`
	ProjectID      uuid.UUID    `json:"project_id"`
	Title          string       `json:"title"`
	Description    string       `json:"description"`
	Status         string       `json:"status"`
	Priority       string       `json:"priority"`
	DueDate        *string      `json:"due_date,omitempty"`
	AssignedUserID *uuid.UUID   `json:"assigned_user_id,omitempty"`
	AssignedUser   *UserSummary `json:"assigned_user,omitempty"`
	CreatedBy      *UserSummary `json:"created_by,omitempty"`
	CreatedAt      time.Time    `json:"created_at"`
	UpdatedAt      time.Time    `json:"updated_at"`
}

type TaskListResponse struct {
	Tasks    []TaskResponse `json:"tasks"`
	Page     int            `json:"page"`
	PageSize int            `json:"page_size"`
	Total    int            `json:"total"`
}

type UserSummary struct {
	ID    uuid.UUID `json:"id"`
	Name  string    `json:"name"`
	Email string    `json:"email"`
}

func ValidatePagination(page, pageSize int) error {
	if page < 1 || page > MaxPageNumber || pageSize < 1 || pageSize > MaxPageSize {
		return errors.New("page or page_size is outside the permitted range")
	}
	return nil
}

func ParseDate(value *string) (*time.Time, error) {
	if value == nil {
		return nil, nil
	}
	parsed, err := time.Parse("2006-01-02", strings.TrimSpace(*value))
	if err != nil {
		return nil, errors.New("due_date must use YYYY-MM-DD format")
	}
	parsed = parsed.UTC()
	return &parsed, nil
}

func FormatDate(value *time.Time) *string {
	if value == nil {
		return nil
	}
	formatted := value.Format("2006-01-02")
	return &formatted
}

func validateTaskDetails(title, description, priority string, dueDate *string, allowDefaultPriority bool) error {
	if strings.TrimSpace(title) == "" || len(strings.TrimSpace(title)) > 250 {
		return errors.New("title is required and must be at most 250 characters")
	}
	if len(description) > 10000 {
		return errors.New("description must be at most 10000 characters")
	}
	if priority == "" && allowDefaultPriority {
		priority = PriorityMedium
	}
	if !validPriority(priority) {
		return errors.New("priority is not supported")
	}
	_, err := ParseDate(dueDate)
	return err
}

func validWritableStatus(status string) bool {
	switch status {
	case StatusTodo, StatusInProgress, StatusReview, StatusCompleted:
		return true
	default:
		return false
	}
}

func validFilterStatus(status string) bool {
	return validWritableStatus(status) || status == StatusBlocked
}

func validPriority(priority string) bool {
	switch priority {
	case PriorityLow, PriorityMedium, PriorityHigh, PriorityUrgent:
		return true
	default:
		return false
	}
}
