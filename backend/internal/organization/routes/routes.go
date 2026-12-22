package routes

import (
	"github.com/gin-gonic/gin"
	"projectsphere/backend/internal/auth"
	"projectsphere/backend/internal/auth/middleware"
	"projectsphere/backend/internal/organization/handler"
)

func Register(
	router *gin.Engine,
	organizationHandler *handler.Handler,
	authenticator middleware.Authenticator,
) {
	group := router.Group("/api/v1/organization")
	group.Use(middleware.RequireAuth(authenticator))
	group.Use(middleware.RequireRoles(auth.RoleOrganizationAdmin))
	group.Use(middleware.RequireTenantRole())

	group.GET("", organizationHandler.GetOrganization)
	group.PATCH("", organizationHandler.UpdateOrganization)
	group.GET("/users", organizationHandler.ListUsers)
	group.POST("/users", organizationHandler.CreateUser)
	group.PATCH("/users/:userID", organizationHandler.UpdateUser)
	group.PATCH("/users/:userID/role", organizationHandler.ChangeUserRole)
	group.POST("/users/:userID/deactivate", organizationHandler.DeactivateUser)
	group.POST("/users/:userID/activate", organizationHandler.ActivateUser)
}
