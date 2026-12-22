package platform

import (
	"github.com/gin-gonic/gin"
	"projectsphere/backend/internal/auth"
	"projectsphere/backend/internal/auth/middleware"
)

func Register(
	router *gin.Engine,
	handler *Handler,
	authenticator middleware.Authenticator,
) {
	group := router.Group("/api/v1/admin/organizations")
	group.Use(middleware.RequireAuth(authenticator))
	group.Use(middleware.RequireRoles(auth.RoleSuperAdmin))
	group.GET("", handler.List)
	group.POST("", handler.Create)
	group.GET("/:tenantID", handler.Get)
	group.PATCH("/:tenantID/status", handler.SetStatus)
}
