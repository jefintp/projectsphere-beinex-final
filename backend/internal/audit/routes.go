package audit

import (
	"github.com/gin-gonic/gin"
	"projectsphere/backend/internal/auth"
	"projectsphere/backend/internal/auth/middleware"
)

func RegisterTenant(router *gin.Engine, handler *Handler, authenticator middleware.Authenticator) {
	group := router.Group("/api/v1/audit-logs")
	group.Use(middleware.RequireAuth(authenticator))
	group.Use(middleware.RequireRoles(auth.RoleOrganizationAdmin))
	group.GET("", handler.Tenant)
}

func RegisterPlatform(router *gin.Engine, handler *Handler, authenticator middleware.Authenticator) {
	group := router.Group("/api/v1/admin/audit-logs")
	group.Use(middleware.RequireAuth(authenticator))
	group.Use(middleware.RequireRoles(auth.RoleSuperAdmin))
	group.GET("", handler.Platform)
}
