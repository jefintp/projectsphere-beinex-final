package routes

import (
	"github.com/gin-gonic/gin"
	"projectsphere/backend/internal/auth"
	"projectsphere/backend/internal/auth/middleware"
	"projectsphere/backend/internal/notifications/handler"
)

func Register(
	router *gin.Engine,
	notificationHandler *handler.Handler,
	authenticator middleware.Authenticator,
) {
	group := router.Group("/api/v1/notifications")
	group.Use(middleware.RequireAuth(authenticator))
	group.Use(middleware.RequireTenantRole())
	group.Use(middleware.RequireRoles(
		auth.RoleOrganizationAdmin,
		auth.RoleProjectManager,
		auth.RoleTeamMember,
	))
	group.GET("", notificationHandler.List)
	group.PATCH("/read-all", notificationHandler.MarkAllRead)
	group.PATCH("/:notificationID/read", notificationHandler.MarkRead)
}
