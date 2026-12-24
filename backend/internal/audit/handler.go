package audit

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"projectsphere/backend/ent"
	"projectsphere/backend/internal/auth"
	"projectsphere/backend/internal/auth/middleware"
	"projectsphere/backend/internal/auth/transport"
)

type Handler struct {
	repository *Repository
}

func NewHandler(repository *Repository) *Handler {
	return &Handler{repository: repository}
}

func (h *Handler) Tenant(c *gin.Context) {
	principal, ok := middleware.Principal(c)
	if !ok {
		transport.WriteError(c, auth.ErrUnauthorized)
		return
	}
	if principal.TenantID == nil || principal.Role != auth.RoleOrganizationAdmin {
		transport.WriteError(c, auth.ErrForbidden)
		return
	}
	page, pageSize, ok := pagination(c)
	if !ok {
		transport.WriteError(c, auth.ErrInvalidRequest)
		return
	}
	items, total, err := h.repository.ListTenant(c.Request.Context(), *principal.TenantID, (page-1)*pageSize, pageSize)
	if err != nil {
		transport.WriteError(c, auth.Internal(err))
		return
	}
	c.JSON(http.StatusOK, auditListResponse(items, total, page, pageSize))
}

func (h *Handler) Platform(c *gin.Context) {
	page, pageSize, ok := pagination(c)
	if !ok {
		transport.WriteError(c, auth.ErrInvalidRequest)
		return
	}
	items, total, err := h.repository.ListPlatform(c.Request.Context(), (page-1)*pageSize, pageSize)
	if err != nil {
		transport.WriteError(c, auth.Internal(err))
		return
	}
	c.JSON(http.StatusOK, auditListResponse(items, total, page, pageSize))
}

func pagination(c *gin.Context) (int, int, bool) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 || page > 1000000 {
		return 0, 0, false
	}
	pageSize, err := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if err != nil || pageSize < 1 || pageSize > 100 {
		return 0, 0, false
	}
	return page, pageSize, true
}

func auditListResponse(items []*ent.AuditLog, total, page, pageSize int) AuditLogListResponse {
	response := AuditLogListResponse{
		Logs: make([]AuditLogResponse, 0, len(items)), Page: page, PageSize: pageSize, Total: total,
	}
	for _, item := range items {
		actorName := ""
		if item.Edges.ActorMembership != nil && item.Edges.ActorMembership.Edges.User != nil {
			actorName = item.Edges.ActorMembership.Edges.User.Name
		}
		response.Logs = append(response.Logs, AuditLogResponse{
			ID: item.ID, Action: item.Action, EntityType: string(item.EntityType),
			EntityID: item.EntityID, TenantID: item.TenantID, ActorUserID: item.ActorUserID,
			ActorMembership: item.ActorMembershipID, ActorName: actorName, CreatedAt: item.CreatedAt,
		})
	}
	return response
}
