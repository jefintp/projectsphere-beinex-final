package routes

import (
	"github.com/gin-gonic/gin"
	"projectsphere/backend/internal/auth"
	"projectsphere/backend/internal/auth/handler"
	"projectsphere/backend/internal/auth/middleware"
	"projectsphere/backend/internal/auth/service"
)

func RegisterAuth(router *gin.Engine, authHandler *handler.Handler, authService *service.Service) {
	group := router.Group("/api/v1/auth")
	group.POST("/register", authHandler.Register)
	group.POST("/login", authHandler.Login)

	protected := group.Group("")
	protected.Use(middleware.RequireAuth(authService))
	protected.Use(middleware.RequireRoles(
		auth.RoleSuperAdmin,
		auth.RoleOrganizationAdmin,
		auth.RoleProjectManager,
		auth.RoleTeamMember,
	))
	protected.GET("/me", authHandler.Profile)
	protected.POST("/logout", authHandler.Logout)
	protected.PATCH("/password", authHandler.ChangePassword)
}
