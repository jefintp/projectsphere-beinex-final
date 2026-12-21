package routes

import (
	"github.com/gin-gonic/gin"
	"projectsphere/backend/internal/auth"
	"projectsphere/backend/internal/auth/middleware"
	"projectsphere/backend/internal/dashboard/handler"
)

func Register(
	router *gin.Engine,
	dashboardHandler *handler.Handler,
	authenticator middleware.Authenticator,
) {
	group := router.Group("/api/v1")
	group.Use(middleware.RequireAuth(authenticator))
	group.Use(middleware.RequireRoles(
		auth.RoleSuperAdmin,
		auth.RoleOrganizationAdmin,
		auth.RoleProjectManager,
		auth.RoleTeamMember,
	))
	group.GET("/dashboard", dashboardHandler.Get)
}
