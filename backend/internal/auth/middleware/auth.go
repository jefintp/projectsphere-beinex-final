package middleware

import (
	"context"
	"strings"

	"github.com/gin-gonic/gin"
	"projectsphere/backend/internal/auth"
	"projectsphere/backend/internal/auth/dto"
	"projectsphere/backend/internal/auth/transport"
)

const principalKey = "projectsphere.auth.principal"

type Authenticator interface {
	Authenticate(ctx context.Context, rawToken string) (dto.Principal, error)
}

func RequireAuth(authenticator Authenticator) gin.HandlerFunc {
	return func(c *gin.Context) {
		parts := strings.Fields(c.GetHeader("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || len(parts[1]) > 8192 {
			transport.WriteError(c, auth.ErrUnauthorized)
			return
		}
		principal, err := authenticator.Authenticate(c.Request.Context(), parts[1])
		if err != nil {
			transport.WriteError(c, err)
			return
		}
		c.Set(principalKey, principal)
		c.Next()
	}
}

func Principal(c *gin.Context) (dto.Principal, bool) {
	value, exists := c.Get(principalKey)
	if !exists {
		return dto.Principal{}, false
	}
	principal, ok := value.(dto.Principal)
	return principal, ok
}
