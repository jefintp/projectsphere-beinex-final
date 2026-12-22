package platform

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"projectsphere/backend/ent"
	"projectsphere/backend/internal/auth"
	authdto "projectsphere/backend/internal/auth/dto"
	"projectsphere/backend/internal/auth/middleware"
	"projectsphere/backend/internal/auth/transport"
)

type Service interface {
	List(context.Context) ([]*ent.Tenant, error)
	Get(context.Context, uuid.UUID) (*ent.Tenant, error)
	CreateOrganization(context.Context, authdto.Principal, CreateOrganizationRequest) (*ent.Tenant, error)
	SetStatus(context.Context, authdto.Principal, uuid.UUID, UpdateStatusRequest) (*ent.Tenant, error)
}

type Handler struct {
	service Service
}

func New(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) List(c *gin.Context) {
	items, err := h.service.List(c.Request.Context())
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	response := OrganizationsResponse{Organizations: make([]OrganizationResponse, 0, len(items))}
	for _, item := range items {
		response.Organizations = append(response.Organizations, organizationResponse(item))
	}
	c.JSON(http.StatusOK, response)
}

func (h *Handler) Get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("tenantID"))
	if err != nil {
		transport.WriteError(c, auth.ErrNotFound)
		return
	}
	item, err := h.service.Get(c.Request.Context(), id)
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"organization": organizationResponse(item)})
}

func (h *Handler) Create(c *gin.Context) {
	var request CreateOrganizationRequest
	if err := transport.BindJSON(c, &request); err != nil {
		transport.WriteError(c, err)
		return
	}
	principal, ok := middleware.Principal(c)
	if !ok {
		transport.WriteError(c, auth.ErrUnauthorized)
		return
	}
	item, err := h.service.CreateOrganization(c.Request.Context(), principal, request)
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"organization": organizationResponse(item)})
}

func (h *Handler) SetStatus(c *gin.Context) {
	id, err := uuid.Parse(c.Param("tenantID"))
	if err != nil {
		transport.WriteError(c, auth.ErrNotFound)
		return
	}
	var request UpdateStatusRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		transport.WriteError(c, auth.ErrInvalidRequest)
		return
	}
	principal, ok := middleware.Principal(c)
	if !ok {
		transport.WriteError(c, auth.ErrUnauthorized)
		return
	}
	item, err := h.service.SetStatus(c.Request.Context(), principal, id, request)
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"organization": organizationResponse(item)})
}

func organizationResponse(item *ent.Tenant) OrganizationResponse {
	return OrganizationResponse{
		ID: item.ID, Slug: item.Slug, Name: item.Name, Status: string(item.Status),
		ContactName: item.ContactName, ContactEmail: item.ContactEmail, ContactPhone: item.ContactPhone,
		CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt,
	}
}
