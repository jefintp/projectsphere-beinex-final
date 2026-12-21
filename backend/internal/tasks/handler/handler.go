package handler

import (
	"context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"projectsphere/backend/internal/auth"
	authdto "projectsphere/backend/internal/auth/dto"
	"projectsphere/backend/internal/auth/middleware"
	"projectsphere/backend/internal/auth/transport"
	"projectsphere/backend/internal/tasks/dto"
)

type TaskService interface {
	CreateTask(context.Context, authdto.Principal, dto.CreateTaskRequest) (dto.TaskResponse, error)
	ListTasks(context.Context, authdto.Principal, dto.TaskListQuery) (dto.TaskListResponse, error)
	GetTask(context.Context, authdto.Principal, uuid.UUID) (dto.TaskResponse, error)
	UpdateTask(context.Context, authdto.Principal, uuid.UUID, dto.UpdateTaskRequest) (dto.TaskResponse, error)
	DeleteTask(context.Context, authdto.Principal, uuid.UUID) error
	AssignTask(context.Context, authdto.Principal, uuid.UUID, dto.AssignTaskRequest) (dto.TaskResponse, error)
	UpdateTaskStatus(context.Context, authdto.Principal, uuid.UUID, dto.UpdateTaskStatusRequest) (dto.TaskResponse, error)
}

type Handler struct {
	service TaskService
}

func New(service TaskService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CreateTask(c *gin.Context) {
	var request dto.CreateTaskRequest
	if err := transport.BindJSON(c, &request); err != nil {
		transport.WriteError(c, err)
		return
	}
	principal, ok := authenticatedPrincipal(c)
	if !ok {
		return
	}
	created, err := h.service.CreateTask(c.Request.Context(), principal, request)
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"task": created})
}

func (h *Handler) ListTasks(c *gin.Context) {
	query, err := taskListQuery(c)
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	principal, ok := authenticatedPrincipal(c)
	if !ok {
		return
	}
	tasks, err := h.service.ListTasks(c.Request.Context(), principal, query)
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, tasks)
}

func (h *Handler) GetTask(c *gin.Context) {
	taskID, ok := requestedID(c, "taskID")
	if !ok {
		return
	}
	principal, ok := authenticatedPrincipal(c)
	if !ok {
		return
	}
	task, err := h.service.GetTask(c.Request.Context(), principal, taskID)
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"task": task})
}

func (h *Handler) UpdateTask(c *gin.Context) {
	taskID, ok := requestedID(c, "taskID")
	if !ok {
		return
	}
	var request dto.UpdateTaskRequest
	if err := transport.BindJSON(c, &request); err != nil {
		transport.WriteError(c, err)
		return
	}
	principal, ok := authenticatedPrincipal(c)
	if !ok {
		return
	}
	updated, err := h.service.UpdateTask(c.Request.Context(), principal, taskID, request)
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"task": updated})
}

func (h *Handler) DeleteTask(c *gin.Context) {
	taskID, ok := requestedID(c, "taskID")
	if !ok {
		return
	}
	principal, ok := authenticatedPrincipal(c)
	if !ok {
		return
	}
	if err := h.service.DeleteTask(c.Request.Context(), principal, taskID); err != nil {
		transport.WriteError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) AssignTask(c *gin.Context) {
	taskID, ok := requestedID(c, "taskID")
	if !ok {
		return
	}
	var request dto.AssignTaskRequest
	if err := transport.BindJSON(c, &request); err != nil {
		transport.WriteError(c, err)
		return
	}
	principal, ok := authenticatedPrincipal(c)
	if !ok {
		return
	}
	updated, err := h.service.AssignTask(c.Request.Context(), principal, taskID, request)
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"task": updated})
}

func (h *Handler) UpdateTaskStatus(c *gin.Context) {
	taskID, ok := requestedID(c, "taskID")
	if !ok {
		return
	}
	var request dto.UpdateTaskStatusRequest
	if err := transport.BindJSON(c, &request); err != nil {
		transport.WriteError(c, err)
		return
	}
	principal, ok := authenticatedPrincipal(c)
	if !ok {
		return
	}
	updated, err := h.service.UpdateTaskStatus(c.Request.Context(), principal, taskID, request)
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"task": updated})
}

func authenticatedPrincipal(c *gin.Context) (authdto.Principal, bool) {
	principal, ok := middleware.Principal(c)
	if !ok {
		transport.WriteError(c, auth.ErrUnauthorized)
	}
	return principal, ok
}

func requestedID(c *gin.Context, parameter string) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param(parameter))
	if err != nil {
		transport.WriteError(c, auth.ErrNotFound)
		return uuid.Nil, false
	}
	return id, true
}

func taskListQuery(c *gin.Context) (dto.TaskListQuery, error) {
	page, err := parseInteger(c.Query("page"), 1)
	if err != nil {
		return dto.TaskListQuery{}, auth.ErrInvalidRequest
	}
	pageSize, err := parseInteger(c.Query("page_size"), dto.DefaultPageSize)
	if err != nil || dto.ValidatePagination(page, pageSize) != nil {
		return dto.TaskListQuery{}, auth.ErrInvalidRequest
	}
	query := dto.TaskListQuery{
		Search:    c.Query("q"),
		Status:    c.Query("status"),
		Priority:  c.Query("priority"),
		DueAfter:  optionalQueryValue(c.Query("due_after")),
		DueBefore: optionalQueryValue(c.Query("due_before")),
		SortBy:    c.DefaultQuery("sort_by", "updated_at"),
		SortOrder: c.DefaultQuery("sort_order", "desc"),
		Page:      page,
		PageSize:  pageSize,
	}
	if raw := c.Query("project_id"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			return dto.TaskListQuery{}, auth.ErrInvalidRequest
		}
		query.ProjectID = &id
	}
	if raw := c.Query("assigned_user_id"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			return dto.TaskListQuery{}, auth.ErrInvalidRequest
		}
		query.AssignedUserID = &id
	}
	return query, nil
}

func optionalQueryValue(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func parseInteger(raw string, fallback int) (int, error) {
	if raw == "" {
		return fallback, nil
	}
	return strconv.Atoi(raw)
}
