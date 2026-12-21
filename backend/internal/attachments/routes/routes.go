package routes

import (
	"github.com/gin-gonic/gin"
	"projectsphere/backend/internal/attachments/handler"
	"projectsphere/backend/internal/auth"
	"projectsphere/backend/internal/auth/middleware"
)

func Register(
	router *gin.Engine,
	attachmentHandler *handler.Handler,
	authenticator middleware.Authenticator,
	authorizer middleware.ResourceAuthorizer,
) {
	group := router.Group("/api/v1/tasks/:taskID/attachments")
	group.Use(middleware.RequireAuth(authenticator))
	group.Use(middleware.RequireTenantRole())
	group.Use(middleware.RequireRoles(
		auth.RoleOrganizationAdmin,
		auth.RoleProjectManager,
		auth.RoleTeamMember,
	))
	group.Use(middleware.RequireTaskAccess(authorizer))
	group.GET("", attachmentHandler.ListAttachments)
	group.POST("", attachmentHandler.UploadAttachment)
	group.GET("/:attachmentID", attachmentHandler.DownloadAttachment)
}
