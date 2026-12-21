package routes

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"projectsphere/backend/internal/auth"
	authdto "projectsphere/backend/internal/auth/dto"
	"projectsphere/backend/internal/dashboard/dto"
	"projectsphere/backend/internal/dashboard/handler"
)

type testAuthenticator struct{}

func (testAuthenticator) Authenticate(_ context.Context, rawToken string) (authdto.Principal, error) {
	if rawToken != "dashboard-test-token" {
		return authdto.Principal{}, auth.ErrInvalidToken
	}
	tenantID := uuid.New()
	return authdto.Principal{Role: auth.RoleOrganizationAdmin, TenantID: &tenantID}, nil
}

type testDashboardService struct{}

func (testDashboardService) Get(_ context.Context, principal authdto.Principal) (dto.Response, error) {
	metrics := dto.OrganizationAdminMetrics{TotalProjects: 2}
	return dto.Response{Role: principal.Role, OrganizationAdmin: &metrics}, nil
}

func TestDashboardRouteRequiresAuthenticationAndReturnsRoleMetrics(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	Register(router, handler.New(testDashboardService{}), testAuthenticator{})

	unauthenticated := httptest.NewRecorder()
	router.ServeHTTP(unauthenticated, httptest.NewRequest(http.MethodGet, "/api/v1/dashboard", nil))
	if unauthenticated.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated status = %d, want %d", unauthenticated.Code, http.StatusUnauthorized)
	}

	request := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard?tenant_id="+uuid.NewString(), nil)
	request.Header.Set("Authorization", "Bearer dashboard-test-token")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("authenticated status = %d, want %d; body: %s", response.Code, http.StatusOK, response.Body.String())
	}
	if body := response.Body.String(); body == "" ||
		!strings.Contains(body, `"role":"ORGANIZATION_ADMIN"`) ||
		!strings.Contains(body, `"total_projects":2`) {
		t.Fatalf("dashboard response did not contain role metrics: %s", body)
	}
}
