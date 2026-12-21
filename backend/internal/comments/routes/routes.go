package routes

import (
	"github.com/gin-gonic/gin"
	"projectsphere/backend/internal/auth"
	"projectsphere/backend/internal/auth/middleware"
	"projectsphere/backend/internal/comments/handler"
)

func Register(
	router *gin.Engine,
	commentHandler *handler.Handler,
	authenticator middleware.Authenticator,
	authorizer middleware.ResourceAuthorizer,
) {
	group := router.Group("/api/v1/tasks/:taskID/comments")
	group.Use(middleware.RequireAuth(authenticator))
	group.Use(middleware.RequireTenantRole())
	group.Use(middleware.RequireRoles(
		auth.RoleOrganizationAdmin,
		auth.RoleProjectManager,
		auth.RoleTeamMember,
	))
	group.Use(middleware.RequireTaskAccess(authorizer))
	group.GET("", commentHandler.ListComments)
	group.POST("", commentHandler.CreateComment)
}
