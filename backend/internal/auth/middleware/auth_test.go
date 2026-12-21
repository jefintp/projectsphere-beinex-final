package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"projectsphere/backend/internal/auth"
	"projectsphere/backend/internal/auth/dto"
	"projectsphere/backend/internal/auth/token"
)

type tokenAuthenticator struct {
	manager *token.Manager
}

func (a tokenAuthenticator) Authenticate(_ context.Context, rawToken string) (dto.Principal, error) {
	claims, err := a.manager.Parse(rawToken)
	if err != nil {
		return dto.Principal{}, auth.ErrInvalidToken
	}
	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return dto.Principal{}, auth.ErrInvalidToken
	}
	return dto.Principal{UserID: userID, Role: claims.Role, TenantID: claims.TenantID}, nil
}

type scopedResourceAuthorizer struct {
	tenantID  uuid.UUID
	projectID uuid.UUID
	taskID    uuid.UUID
}

func (a scopedResourceAuthorizer) CanAccessProject(_ context.Context, principal dto.Principal, id uuid.UUID) error {
	if principal.TenantID == nil || *principal.TenantID != a.tenantID || id != a.projectID {
		return auth.ErrNotFound
	}
	return nil
}

func (a scopedResourceAuthorizer) CanAccessTask(_ context.Context, principal dto.Principal, id uuid.UUID) error {
	if principal.TenantID == nil || *principal.TenantID != a.tenantID || id != a.taskID {
		return auth.ErrNotFound
	}
	return nil
}

func TestRequireAuthRejectsMissingInvalidAndExpiredTokens(t *testing.T) {
	gin.SetMode(gin.TestMode)
	secret := []byte("0123456789abcdef0123456789abcdef")
	manager, err := token.NewManager(secret, "projectsphere-test", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	expired, err := jwt.NewWithClaims(jwt.SigningMethodHS256, token.Claims{
		Role: auth.RoleTeamMember,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "projectsphere-test",
			Subject:   uuid.NewString(),
			ID:        uuid.NewString(),
			IssuedAt:  jwt.NewNumericDate(now.Add(-2 * time.Hour)),
			NotBefore: jwt.NewNumericDate(now.Add(-2 * time.Hour)),
			ExpiresAt: jwt.NewNumericDate(now.Add(-time.Hour)),
		},
	}).SignedString(secret)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name       string
		header     string
		wantStatus int
	}{
		{name: "missing token", wantStatus: http.StatusUnauthorized},
		{name: "invalid token", header: "Bearer not-a-jwt", wantStatus: http.StatusUnauthorized},
		{name: "expired token", header: "Bearer " + expired, wantStatus: http.StatusUnauthorized},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			router := gin.New()
			router.GET("/protected", RequireAuth(tokenAuthenticator{manager: manager}), func(c *gin.Context) {
				c.Status(http.StatusNoContent)
			})
			request := httptest.NewRequest(http.MethodGet, "/protected", nil)
			if test.header != "" {
				request.Header.Set("Authorization", test.header)
			}
			response := httptest.NewRecorder()

			router.ServeHTTP(response, request)
			if response.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", response.Code, test.wantStatus)
			}
		})
	}
}

func TestRoleAndTenantMiddlewareRejectUnauthorizedPrincipals(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		name       string
		principal  dto.Principal
		middleware gin.HandlerFunc
		wantStatus int
	}{
		{
			name:       "team member cannot use manager route",
			principal:  dto.Principal{Role: auth.RoleTeamMember},
			middleware: RequireRoles(auth.RoleOrganizationAdmin, auth.RoleProjectManager),
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "super admin has no tenant business context",
			principal:  dto.Principal{Role: auth.RoleSuperAdmin},
			middleware: RequireTenantRole(),
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "tenant role without tenant is rejected",
			principal:  dto.Principal{Role: auth.RoleProjectManager},
			middleware: RequireTenantRole(),
			wantStatus: http.StatusForbidden,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			router := gin.New()
			router.GET("/protected", func(c *gin.Context) {
				c.Set(principalKey, test.principal)
				c.Next()
			}, test.middleware, func(c *gin.Context) {
				c.Status(http.StatusNoContent)
			})
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/protected", nil))
			if response.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", response.Code, test.wantStatus)
			}
		})
	}
}

func TestProjectAccessMiddlewareRejectsCrossTenantIDs(t *testing.T) {
	gin.SetMode(gin.TestMode)
	principalTenantID := uuid.New()
	otherTenantID := uuid.New()
	projectID := uuid.New()
	authorizer := scopedResourceAuthorizer{tenantID: otherTenantID, projectID: projectID}
	router := gin.New()
	router.GET("/projects/:projectID",
		func(c *gin.Context) {
			c.Set(principalKey, dto.Principal{
				Role:     auth.RoleProjectManager,
				TenantID: &principalTenantID,
			})
			c.Next()
		},
		RequireProjectAccess(authorizer),
		func(c *gin.Context) { c.Status(http.StatusNoContent) },
	)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/projects/"+projectID.String(), nil))
	if response.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant status = %d, want %d", response.Code, http.StatusNotFound)
	}
}
