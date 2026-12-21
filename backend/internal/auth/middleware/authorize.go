package middleware

import (
	"context"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"projectsphere/backend/internal/auth"
	"projectsphere/backend/internal/auth/dto"
	"projectsphere/backend/internal/auth/transport"
)

type ResourceAuthorizer interface {
	CanAccessProject(context.Context, dto.Principal, uuid.UUID) error
	CanAccessTask(context.Context, dto.Principal, uuid.UUID) error
}

func RequireRoles(allowedRoles ...string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(allowedRoles))
	for _, role := range allowedRoles {
		allowed[role] = struct{}{}
	}
	return func(c *gin.Context) {
		principal, ok := Principal(c)
		if !ok {
			transport.WriteError(c, auth.ErrUnauthorized)
			return
		}
		if _, ok := allowed[principal.Role]; !ok {
			transport.WriteError(c, auth.ErrForbidden)
			return
		}
		c.Next()
	}
}

func RequireTenantRole() gin.HandlerFunc {
	return func(c *gin.Context) {
		principal, ok := Principal(c)
		if !ok {
			transport.WriteError(c, auth.ErrUnauthorized)
			return
		}
		if !auth.IsTenantRole(principal.Role) || principal.TenantID == nil {
			transport.WriteError(c, auth.ErrForbidden)
			return
		}
		c.Next()
	}
}

func RequireProjectAccess(authorizer ResourceAuthorizer) gin.HandlerFunc {
	return requireResourceAccess("projectID", authorizer.CanAccessProject)
}

func RequireTaskAccess(authorizer ResourceAuthorizer) gin.HandlerFunc {
	return requireResourceAccess("taskID", authorizer.CanAccessTask)
}

type resourceCheck func(context.Context, dto.Principal, uuid.UUID) error

func requireResourceAccess(param string, check resourceCheck) gin.HandlerFunc {
	return func(c *gin.Context) {
		principal, ok := Principal(c)
		if !ok {
			transport.WriteError(c, auth.ErrUnauthorized)
			return
		}
		rawID := strings.TrimSpace(c.Param(param))
		resourceID, err := uuid.Parse(rawID)
		if err != nil {
			transport.WriteError(c, auth.ErrNotFound)
			return
		}
		if err := check(c.Request.Context(), principal, resourceID); err != nil {
			transport.WriteError(c, err)
			return
		}
		c.Next()
	}
}
