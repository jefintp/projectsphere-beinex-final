package routes

import (
	"github.com/gin-gonic/gin"
	"projectsphere/backend/internal/auth"
	"projectsphere/backend/internal/auth/middleware"
	"projectsphere/backend/internal/tasks/handler"
)

func Register(
	router *gin.Engine,
	taskHandler *handler.Handler,
	authenticator middleware.Authenticator,
	authorizer middleware.ResourceAuthorizer,
) {
	group := router.Group("/api/v1/tasks")
	group.Use(middleware.RequireAuth(authenticator))
	group.Use(middleware.RequireTenantRole())

	read := group.Group("")
	read.Use(middleware.RequireRoles(
		auth.RoleOrganizationAdmin,
		auth.RoleProjectManager,
		auth.RoleTeamMember,
	))
	read.GET("", taskHandler.ListTasks)
	read.GET("/:taskID", middleware.RequireTaskAccess(authorizer), taskHandler.GetTask)
	read.PATCH(
		"/:taskID/status",
		middleware.RequireTaskAccess(authorizer),
		taskHandler.UpdateTaskStatus,
	)

	manage := group.Group("")
	manage.Use(middleware.RequireRoles(auth.RoleOrganizationAdmin, auth.RoleProjectManager))
	manage.POST("", taskHandler.CreateTask)
	manage.PUT("/:taskID", middleware.RequireTaskAccess(authorizer), taskHandler.UpdateTask)
	manage.DELETE("/:taskID", middleware.RequireTaskAccess(authorizer), taskHandler.DeleteTask)
	manage.PATCH(
		"/:taskID/assignee",
		middleware.RequireTaskAccess(authorizer),
		taskHandler.AssignTask,
	)
}
