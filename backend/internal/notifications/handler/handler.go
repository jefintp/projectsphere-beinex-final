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
	"projectsphere/backend/internal/notifications/dto"
)

type NotificationService interface {
	List(context.Context, authdto.Principal, dto.ListQuery) (dto.ListResponse, error)
	MarkRead(context.Context, authdto.Principal, uuid.UUID) (dto.NotificationResponse, error)
	MarkAllRead(context.Context, authdto.Principal) (dto.MarkAllReadResponse, error)
}

type Handler struct {
	service NotificationService
}

func New(service NotificationService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) List(c *gin.Context) {
	query, err := listQuery(c)
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	principal, ok := authenticatedPrincipal(c)
	if !ok {
		return
	}
	response, err := h.service.List(c.Request.Context(), principal, query)
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, response)
}

func (h *Handler) MarkRead(c *gin.Context) {
	notificationID, err := uuid.Parse(c.Param("notificationID"))
	if err != nil {
		transport.WriteError(c, auth.ErrNotFound)
		return
	}
	principal, ok := authenticatedPrincipal(c)
	if !ok {
		return
	}
	response, err := h.service.MarkRead(c.Request.Context(), principal, notificationID)
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"notification": response})
}

func (h *Handler) MarkAllRead(c *gin.Context) {
	principal, ok := authenticatedPrincipal(c)
	if !ok {
		return
	}
	response, err := h.service.MarkAllRead(c.Request.Context(), principal)
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, response)
}

func authenticatedPrincipal(c *gin.Context) (authdto.Principal, bool) {
	principal, ok := middleware.Principal(c)
	if !ok {
		transport.WriteError(c, auth.ErrUnauthorized)
	}
	return principal, ok
}

func listQuery(c *gin.Context) (dto.ListQuery, error) {
	page, err := parseInteger(c.Query("page"), 1)
	if err != nil {
		return dto.ListQuery{}, auth.ErrInvalidRequest
	}
	pageSize, err := parseInteger(c.Query("page_size"), dto.DefaultPageSize)
	if err != nil {
		return dto.ListQuery{}, auth.ErrInvalidRequest
	}
	query := dto.ListQuery{Page: page, PageSize: pageSize}
	if err := query.Validate(); err != nil {
		return dto.ListQuery{}, auth.ErrInvalidRequest
	}
	return query, nil
}

func parseInteger(raw string, fallback int) (int, error) {
	if raw == "" {
		return fallback, nil
	}
	return strconv.Atoi(raw)
}
