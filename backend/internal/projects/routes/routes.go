package routes

import (
	"github.com/gin-gonic/gin"
	"projectsphere/backend/internal/auth"
	"projectsphere/backend/internal/auth/middleware"
	"projectsphere/backend/internal/projects/handler"
)

func Register(
	router *gin.Engine,
	projectHandler *handler.Handler,
	authenticator middleware.Authenticator,
	authorizer middleware.ResourceAuthorizer,
) {
	group := router.Group("/api/v1/projects")
	group.Use(middleware.RequireAuth(authenticator))
	group.Use(middleware.RequireTenantRole())

	read := group.Group("")
	read.Use(middleware.RequireRoles(
		auth.RoleOrganizationAdmin,
		auth.RoleProjectManager,
		auth.RoleTeamMember,
	))
	read.GET("", projectHandler.ListProjects)
	read.GET("/:projectID", middleware.RequireProjectAccess(authorizer), projectHandler.GetProject)
	read.GET(
		"/:projectID/members",
		middleware.RequireProjectAccess(authorizer),
		projectHandler.ListMembers,
	)

	manage := group.Group("")
	manage.Use(middleware.RequireRoles(auth.RoleOrganizationAdmin, auth.RoleProjectManager))
	manage.POST("", projectHandler.CreateProject)
	manage.PUT("/:projectID", middleware.RequireProjectAccess(authorizer), projectHandler.UpdateProject)
	manage.DELETE("/:projectID", middleware.RequireProjectAccess(authorizer), projectHandler.ArchiveProject)
	manage.GET(
		"/:projectID/eligible-members",
		middleware.RequireProjectAccess(authorizer),
		projectHandler.ListEligibleMembers,
	)
	manage.POST(
		"/:projectID/members",
		middleware.RequireProjectAccess(authorizer),
		projectHandler.AddMember,
	)
	manage.DELETE(
		"/:projectID/members/:userID",
		middleware.RequireProjectAccess(authorizer),
		projectHandler.RemoveMember,
	)
}
