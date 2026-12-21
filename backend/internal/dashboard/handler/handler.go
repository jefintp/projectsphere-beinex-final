package handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"projectsphere/backend/internal/auth"
	authdto "projectsphere/backend/internal/auth/dto"
	"projectsphere/backend/internal/auth/middleware"
	"projectsphere/backend/internal/auth/transport"
	"projectsphere/backend/internal/dashboard/dto"
)

type DashboardService interface {
	Get(ctx context.Context, principal authdto.Principal) (dto.Response, error)
}

type Handler struct {
	service DashboardService
}

func New(service DashboardService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Get(c *gin.Context) {
	principal, ok := middleware.Principal(c)
	if !ok {
		transport.WriteError(c, auth.ErrUnauthorized)
		return
	}
	response, err := h.service.Get(c.Request.Context(), principal)
	if err != nil {
		transport.WriteError(c, err)
		return
	}
	c.JSON(http.StatusOK, response)
}
