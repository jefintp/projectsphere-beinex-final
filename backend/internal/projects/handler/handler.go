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
	"projectsphere/backend/internal/projects/dto"
)

type ProjectService interface {
	CreateProject(context.Context, authdto.Principal, dto.CreateProjectRequest) (dto.ProjectResponse, error)
	ListProjects(context.Context, authdto.Principal, dto.ProjectListQuery) (dto.ProjectListResponse, error)
	GetProject(context.Context, authdto.Principal, uuid.UUID) (dto.ProjectResponse, error)
	UpdateProject(context.Context, authdto.Principal, uuid.UUID, dto.UpdateProjectRequest) (dto.ProjectResponse, error)
	ArchiveProject(context.Context, authdto.Principal, uuid.UUID) error
	ListMembers(context.Context, authdto.Principal, uuid.UUID, int, int) (dto.ProjectMemberListResponse, error)
	ListEligibleMembers(
		context.Context,
		authdto.Principal,
		uuid.UUID,
		dto.EligibleMembersQuery,
	) (dto.EligibleMemberListResponse, error)
	AddMember(context.Context, authdto.Principal, uuid.UUID, dto.AddProjectMemberRequest) (dto.ProjectMemberResponse, error)
	RemoveMember(context.Context, authdto.Principal, uuid.UUID, uuid.UUID) error
}

type Handler struct {
	service ProjectService
}

func New(service ProjectService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CreateProject(c *gin.Context) {
	var request dto.CreateProjectRequest
	if err := transport.BindJSON(c, &request); err != nil {
		transport.WriteError(c, err)
		return
	}
	principal, ok := authenticatedPrincipal(c)
	if !ok {
		return
	}
	created, err := h.service.CreateProject(c.Request.Context(), principal, request)
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"project": created})
}

func (h *Handler) ListProjects(c *gin.Context) {
	query, err := projectListQuery(c)
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	principal, ok := authenticatedPrincipal(c)
	if !ok {
		return
	}
	projects, err := h.service.ListProjects(c.Request.Context(), principal, query)
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, projects)
}

func (h *Handler) GetProject(c *gin.Context) {
	projectID, ok := requestedID(c, "projectID")
	if !ok {
		return
	}
	principal, ok := authenticatedPrincipal(c)
	if !ok {
		return
	}
	project, err := h.service.GetProject(c.Request.Context(), principal, projectID)
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"project": project})
}

func (h *Handler) UpdateProject(c *gin.Context) {
	projectID, ok := requestedID(c, "projectID")
	if !ok {
		return
	}
	var request dto.UpdateProjectRequest
	if err := transport.BindJSON(c, &request); err != nil {
		transport.WriteError(c, err)
		return
	}
	principal, ok := authenticatedPrincipal(c)
	if !ok {
		return
	}
	updated, err := h.service.UpdateProject(c.Request.Context(), principal, projectID, request)
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"project": updated})
}

func (h *Handler) ArchiveProject(c *gin.Context) {
	projectID, ok := requestedID(c, "projectID")
	if !ok {
		return
	}
	principal, ok := authenticatedPrincipal(c)
	if !ok {
		return
	}
	if err := h.service.ArchiveProject(c.Request.Context(), principal, projectID); err != nil {
		transport.WriteError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ListMembers(c *gin.Context) {
	projectID, ok := requestedID(c, "projectID")
	if !ok {
		return
	}
	page, pageSize, err := parsePagination(c)
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	principal, ok := authenticatedPrincipal(c)
	if !ok {
		return
	}
	members, err := h.service.ListMembers(c.Request.Context(), principal, projectID, page, pageSize)
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, members)
}

func (h *Handler) ListEligibleMembers(c *gin.Context) {
	projectID, ok := requestedID(c, "projectID")
	if !ok {
		return
	}
	page, pageSize, err := parsePagination(c)
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	principal, ok := authenticatedPrincipal(c)
	if !ok {
		return
	}
	members, err := h.service.ListEligibleMembers(c.Request.Context(), principal, projectID, dto.EligibleMembersQuery{
		Search:   c.Query("q"),
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, members)
}

func (h *Handler) AddMember(c *gin.Context) {
	projectID, ok := requestedID(c, "projectID")
	if !ok {
		return
	}
	var request dto.AddProjectMemberRequest
	if err := transport.BindJSON(c, &request); err != nil {
		transport.WriteError(c, err)
		return
	}
	principal, ok := authenticatedPrincipal(c)
	if !ok {
		return
	}
	member, err := h.service.AddMember(c.Request.Context(), principal, projectID, request)
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"member": member})
}

func (h *Handler) RemoveMember(c *gin.Context) {
	projectID, ok := requestedID(c, "projectID")
	if !ok {
		return
	}
	userID, ok := requestedID(c, "userID")
	if !ok {
		return
	}
	principal, ok := authenticatedPrincipal(c)
	if !ok {
		return
	}
	if err := h.service.RemoveMember(c.Request.Context(), principal, projectID, userID); err != nil {
		transport.WriteError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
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

func projectListQuery(c *gin.Context) (dto.ProjectListQuery, error) {
	page, pageSize, err := parsePagination(c)
	if err != nil {
		return dto.ProjectListQuery{}, err
	}
	return dto.ProjectListQuery{
		Search:    c.Query("q"),
		Status:    c.Query("status"),
		Priority:  c.Query("priority"),
		SortBy:    c.DefaultQuery("sort_by", "updated_at"),
		SortOrder: c.DefaultQuery("sort_order", "desc"),
		Page:      page,
		PageSize:  pageSize,
	}, nil
}

func parsePagination(c *gin.Context) (int, int, error) {
	page, err := parseInteger(c.Query("page"), 1)
	if err != nil {
		return 0, 0, auth.ErrInvalidRequest
	}
	pageSize, err := parseInteger(c.Query("page_size"), dto.DefaultPageSize)
	if err != nil || dto.ValidatePagination(page, pageSize) != nil {
		return 0, 0, auth.ErrInvalidRequest
	}
	return page, pageSize, nil
}

func parseInteger(raw string, fallback int) (int, error) {
	if raw == "" {
		return fallback, nil
	}
	return strconv.Atoi(raw)
}
