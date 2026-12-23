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
	"projectsphere/backend/internal/organization/dto"
)

type OrganizationService interface {
	GetOrganization(ctx context.Context, principal authdto.Principal) (dto.OrganizationResponse, error)
	UpdateOrganization(ctx context.Context, principal authdto.Principal, request dto.UpdateOrganizationRequest) (dto.OrganizationResponse, error)
	ListUsers(
		ctx context.Context,
		principal authdto.Principal,
		page,
		pageSize int,
		roleCode string,
	) (dto.UserListResponse, error)
	CreateUser(ctx context.Context, principal authdto.Principal, request dto.CreateUserRequest) (dto.UserResponse, error)
	UpdateUser(ctx context.Context, principal authdto.Principal, userID uuid.UUID, request dto.UpdateUserRequest) (dto.UserResponse, error)
	ChangeUserRole(ctx context.Context, principal authdto.Principal, userID uuid.UUID, request dto.ChangeUserRoleRequest) (dto.UserResponse, error)
	DeactivateUser(ctx context.Context, principal authdto.Principal, userID uuid.UUID) (dto.UserResponse, error)
	ActivateUser(ctx context.Context, principal authdto.Principal, userID uuid.UUID) (dto.UserResponse, error)
}

type Handler struct {
	service OrganizationService
}

func New(service OrganizationService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetOrganization(c *gin.Context) {
	principal, ok := authenticatedPrincipal(c)
	if !ok {
		return
	}
	organization, err := h.service.GetOrganization(c.Request.Context(), principal)
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"organization": organization})
}

func (h *Handler) UpdateOrganization(c *gin.Context) {
	var request dto.UpdateOrganizationRequest
	if err := transport.BindJSON(c, &request); err != nil {
		transport.WriteError(c, err)
		return
	}
	principal, ok := authenticatedPrincipal(c)
	if !ok {
		return
	}
	organization, err := h.service.UpdateOrganization(c.Request.Context(), principal, request)
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"organization": organization})
}

func (h *Handler) ListUsers(c *gin.Context) {
	page, pageSize, err := pagination(c)
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	principal, ok := authenticatedPrincipal(c)
	if !ok {
		return
	}
	roleCode := c.Query("role_code")
	if roleCode != "" && roleCode != auth.RoleProjectManager {
		transport.WriteError(c, auth.ErrInvalidRequest)
		return
	}
	users, err := h.service.ListUsers(c.Request.Context(), principal, page, pageSize, roleCode)
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, users)
}

func (h *Handler) CreateUser(c *gin.Context) {
	var request dto.CreateUserRequest
	if err := transport.BindJSON(c, &request); err != nil {
		transport.WriteError(c, err)
		return
	}
	principal, ok := authenticatedPrincipal(c)
	if !ok {
		return
	}
	createdUser, err := h.service.CreateUser(c.Request.Context(), principal, request)
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"user": createdUser})
}

func (h *Handler) UpdateUser(c *gin.Context) {
	userID, ok := requestedUserID(c)
	if !ok {
		return
	}
	var request dto.UpdateUserRequest
	if err := transport.BindJSON(c, &request); err != nil {
		transport.WriteError(c, err)
		return
	}
	principal, ok := authenticatedPrincipal(c)
	if !ok {
		return
	}
	updatedUser, err := h.service.UpdateUser(c.Request.Context(), principal, userID, request)
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": updatedUser})
}

func (h *Handler) ChangeUserRole(c *gin.Context) {
	userID, ok := requestedUserID(c)
	if !ok {
		return
	}
	var request dto.ChangeUserRoleRequest
	if err := transport.BindJSON(c, &request); err != nil {
		transport.WriteError(c, err)
		return
	}
	principal, ok := authenticatedPrincipal(c)
	if !ok {
		return
	}
	updatedUser, err := h.service.ChangeUserRole(c.Request.Context(), principal, userID, request)
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": updatedUser})
}

func (h *Handler) DeactivateUser(c *gin.Context) {
	userID, ok := requestedUserID(c)
	if !ok {
		return
	}
	principal, ok := authenticatedPrincipal(c)
	if !ok {
		return
	}
	deactivatedUser, err := h.service.DeactivateUser(c.Request.Context(), principal, userID)
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": deactivatedUser})
}

func (h *Handler) ActivateUser(c *gin.Context) {
	userID, ok := requestedUserID(c)
	if !ok {
		return
	}
	principal, ok := authenticatedPrincipal(c)
	if !ok {
		return
	}
	activatedUser, err := h.service.ActivateUser(c.Request.Context(), principal, userID)
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": activatedUser})
}

func authenticatedPrincipal(c *gin.Context) (authdto.Principal, bool) {
	principal, ok := middleware.Principal(c)
	if !ok {
		transport.WriteError(c, auth.ErrUnauthorized)
	}
	return principal, ok
}

func requestedUserID(c *gin.Context) (uuid.UUID, bool) {
	userID, err := uuid.Parse(c.Param("userID"))
	if err != nil {
		transport.WriteError(c, auth.ErrNotFound)
		return uuid.Nil, false
	}
	return userID, true
}

func pagination(c *gin.Context) (int, int, error) {
	page, err := parsePageValue(c.Query("page"), 1)
	if err != nil {
		return 0, 0, auth.ErrInvalidRequest
	}
	pageSize, err := parsePageValue(c.Query("page_size"), dto.DefaultPageSize)
	if err != nil || dto.ValidatePagination(page, pageSize) != nil {
		return 0, 0, auth.ErrInvalidRequest
	}
	return page, pageSize, nil
}

func parsePageValue(raw string, fallback int) (int, error) {
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, err
	}
	return value, nil
}
