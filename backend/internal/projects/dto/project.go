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
	StatusPlanned   = "PLANNED"
	StatusActive    = "ACTIVE"
	StatusOnHold    = "ON_HOLD"
	StatusCompleted = "COMPLETED"
	StatusArchived  = "ARCHIVED"
)

const (
	PriorityLow    = "LOW"
	PriorityMedium = "MEDIUM"
	PriorityHigh   = "HIGH"
	PriorityUrgent = "URGENT"
)

type CreateProjectRequest struct {
	Name             string     `json:"name"`
	Description      string     `json:"description"`
	ProjectManagerID *uuid.UUID `json:"project_manager_id,omitempty"`
	Status           string     `json:"status,omitempty"`
	Priority         string     `json:"priority,omitempty"`
	StartDate        *string    `json:"start_date,omitempty"`
	EndDate          *string    `json:"end_date,omitempty"`
}

func (r CreateProjectRequest) Validate() error {
	if r.ProjectManagerID != nil && *r.ProjectManagerID == uuid.Nil {
		return errors.New("project_manager_id must be a valid user ID")
	}
	if err := validateProjectFields(r.Name, r.Description, r.Status, r.Priority, r.StartDate, r.EndDate, true); err != nil {
		return err
	}
	return nil
}

type UpdateProjectRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Status      string  `json:"status"`
	Priority    string  `json:"priority"`
	StartDate   *string `json:"start_date,omitempty"`
	EndDate     *string `json:"end_date,omitempty"`
}

func (r UpdateProjectRequest) Validate() error {
	return validateProjectFields(r.Name, r.Description, r.Status, r.Priority, r.StartDate, r.EndDate, false)
}

type ProjectListQuery struct {
	Search    string
	Status    string
	Priority  string
	SortBy    string
	SortOrder string
	Page      int
	PageSize  int
}

func (q ProjectListQuery) Validate() error {
	if len(q.Search) > 100 {
		return errors.New("search must be at most 100 characters")
	}
	if q.Status != "" && !validStatus(q.Status) {
		return errors.New("status is not supported")
	}
	if q.Priority != "" && !validPriority(q.Priority) {
		return errors.New("priority is not supported")
	}
	switch q.SortBy {
	case "name", "created_at", "updated_at", "start_date", "priority":
	default:
		return errors.New("sort_by is not supported")
	}
	if q.SortOrder != "asc" && q.SortOrder != "desc" {
		return errors.New("sort_order must be asc or desc")
	}
	if err := ValidatePagination(q.Page, q.PageSize); err != nil {
		return err
	}
	return nil
}

type ProjectResponse struct {
	ID              uuid.UUID     `json:"id"`
	TenantID        uuid.UUID     `json:"tenant_id"`
	Name            string        `json:"name"`
	Description     string        `json:"description"`
	Status          string        `json:"status"`
	Priority        string        `json:"priority"`
	StartDate       *string       `json:"start_date,omitempty"`
	EndDate         *string       `json:"end_date,omitempty"`
	ProjectManagers []UserSummary `json:"project_managers,omitempty"`
	CreatedBy       *UserSummary  `json:"created_by,omitempty"`
	CreatedAt       time.Time     `json:"created_at"`
	UpdatedAt       time.Time     `json:"updated_at"`
}

type ProjectListResponse struct {
	Projects []ProjectResponse `json:"projects"`
	Page     int               `json:"page"`
	PageSize int               `json:"page_size"`
	Total    int               `json:"total"`
}

type AddProjectMemberRequest struct {
	UserID uuid.UUID `json:"user_id"`
}

func (r AddProjectMemberRequest) Validate() error {
	if r.UserID == uuid.Nil {
		return errors.New("user_id is required")
	}
	return nil
}

type UserSummary struct {
	ID    uuid.UUID `json:"id"`
	Name  string    `json:"name"`
	Email string    `json:"email"`
}

type ProjectMemberResponse struct {
	ID       uuid.UUID   `json:"id"`
	User     UserSummary `json:"user"`
	RoleCode string      `json:"role_code"`
	Status   string      `json:"status"`
	JoinedAt time.Time   `json:"joined_at"`
}

type ProjectMemberListResponse struct {
	Members  []ProjectMemberResponse `json:"members"`
	Page     int                     `json:"page"`
	PageSize int                     `json:"page_size"`
	Total    int                     `json:"total"`
}

type EligibleMembersQuery struct {
	Search   string
	Page     int
	PageSize int
}

func (q EligibleMembersQuery) Validate() error {
	if len(strings.TrimSpace(q.Search)) > 100 {
		return errors.New("search must be at most 100 characters")
	}
	return ValidatePagination(q.Page, q.PageSize)
}

type EligibleMemberResponse struct {
	User     UserSummary `json:"user"`
	RoleCode string      `json:"role_code"`
}

type EligibleMemberListResponse struct {
	Users    []EligibleMemberResponse `json:"users"`
	Page     int                      `json:"page"`
	PageSize int                      `json:"page_size"`
	Total    int                      `json:"total"`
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
		return nil, errors.New("dates must use YYYY-MM-DD format")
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

func validateProjectFields(
	name string,
	description string,
	status string,
	priority string,
	startDate *string,
	endDate *string,
	allowDefaultStatus bool,
) error {
	if strings.TrimSpace(name) == "" || len(strings.TrimSpace(name)) > 200 {
		return errors.New("name is required and must be at most 200 characters")
	}
	if len(description) > 10000 {
		return errors.New("description must be at most 10000 characters")
	}
	if status == "" && allowDefaultStatus {
		status = StatusPlanned
	}
	if !validStatus(status) {
		return errors.New("status is not supported")
	}
	if priority == "" && allowDefaultStatus {
		priority = PriorityMedium
	}
	if !validPriority(priority) {
		return errors.New("priority is not supported")
	}
	start, err := ParseDate(startDate)
	if err != nil {
		return err
	}
	end, err := ParseDate(endDate)
	if err != nil {
		return err
	}
	if start != nil && end != nil && end.Before(*start) {
		return errors.New("end_date cannot be before start_date")
	}
	return nil
}

func validPriority(priority string) bool {
	switch priority {
	case PriorityLow, PriorityMedium, PriorityHigh, PriorityUrgent:
		return true
	default:
		return false
	}
}

func validStatus(status string) bool {
	switch status {
	case StatusPlanned, StatusActive, StatusOnHold, StatusCompleted, StatusArchived:
		return true
	default:
		return false
	}
}
