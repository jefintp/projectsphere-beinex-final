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
	"projectsphere/backend/internal/organization/dto"
	"projectsphere/backend/internal/organization/handler"
)

type testAuthenticator struct {
	principal authdto.Principal
}

func (a testAuthenticator) Authenticate(context.Context, string) (authdto.Principal, error) {
	return a.principal, nil
}

type testOrganizationService struct {
	listUsersCalls  int
	listUsersRole   string
	updateUserCalls int
}

func (*testOrganizationService) GetOrganization(context.Context, authdto.Principal) (dto.OrganizationResponse, error) {
	return dto.OrganizationResponse{Name: "Example"}, nil
}

func (*testOrganizationService) UpdateOrganization(
	context.Context,
	authdto.Principal,
	dto.UpdateOrganizationRequest,
) (dto.OrganizationResponse, error) {
	return dto.OrganizationResponse{Name: "Updated"}, nil
}

func (s *testOrganizationService) ListUsers(
	_ context.Context,
	_ authdto.Principal,
	_ int,
	_ int,
	roleCode string,
) (dto.UserListResponse, error) {
	s.listUsersCalls++
	s.listUsersRole = roleCode
	return dto.UserListResponse{
		Users: []dto.UserResponse{{
			ID:       uuid.New(),
			Name:     "Tenant User",
			Email:    "tenant@example.com",
			RoleCode: auth.RoleTeamMember,
		}},
		Page:     1,
		PageSize: dto.DefaultPageSize,
		Total:    1,
	}, nil
}

func (*testOrganizationService) CreateUser(
	context.Context,
	authdto.Principal,
	dto.CreateUserRequest,
) (dto.UserResponse, error) {
	return dto.UserResponse{}, nil
}

func (s *testOrganizationService) UpdateUser(
	context.Context,
	authdto.Principal,
	uuid.UUID,
	dto.UpdateUserRequest,
) (dto.UserResponse, error) {
	s.updateUserCalls++
	return dto.UserResponse{}, nil
}

func (*testOrganizationService) ChangeUserRole(
	context.Context,
	authdto.Principal,
	uuid.UUID,
	dto.ChangeUserRoleRequest,
) (dto.UserResponse, error) {
	return dto.UserResponse{}, nil
}

func (*testOrganizationService) DeactivateUser(
	context.Context,
	authdto.Principal,
	uuid.UUID,
) (dto.UserResponse, error) {
	return dto.UserResponse{}, nil
}

func (*testOrganizationService) ActivateUser(
	context.Context,
	authdto.Principal,
	uuid.UUID,
) (dto.UserResponse, error) {
	return dto.UserResponse{}, nil
}

func newTestRouter(principal authdto.Principal, service *testOrganizationService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	Register(router, handler.New(service), testAuthenticator{principal: principal})
	return router
}

func TestOrganizationAdminCanListUsersWithoutExposingPasswordData(t *testing.T) {
	tenantID := uuid.New()
	service := &testOrganizationService{}
	router := newTestRouter(authdto.Principal{
		UserID:   uuid.New(),
		Role:     auth.RoleOrganizationAdmin,
		TenantID: &tenantID,
	}, service)

	request := httptest.NewRequest(http.MethodGet, "/api/v1/organization/users?role_code=PROJECT_MANAGER", nil)
	request.Header.Set("Authorization", "Bearer test-token")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if service.listUsersCalls != 1 {
		t.Fatalf("ListUsers calls = %d, want 1", service.listUsersCalls)
	}
	if service.listUsersRole != auth.RoleProjectManager {
		t.Fatalf("ListUsers role filter = %q, want %q", service.listUsersRole, auth.RoleProjectManager)
	}
	if strings.Contains(recorder.Body.String(), "password") {
		t.Fatalf("response exposed password-related data: %s", recorder.Body.String())
	}
}

func TestNonOrganizationAdminCannotListUsers(t *testing.T) {
	tenantID := uuid.New()
	service := &testOrganizationService{}
	router := newTestRouter(authdto.Principal{
		UserID:   uuid.New(),
		Role:     auth.RoleProjectManager,
		TenantID: &tenantID,
	}, service)

	request := httptest.NewRequest(http.MethodGet, "/api/v1/organization/users", nil)
	request.Header.Set("Authorization", "Bearer test-token")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d; body: %s", recorder.Code, http.StatusForbidden, recorder.Body.String())
	}
	if service.listUsersCalls != 0 {
		t.Fatal("ListUsers service was called for an unauthorized role")
	}
}

func TestOrdinaryUserUpdateRejectsRoleAndTenantFields(t *testing.T) {
	tenantID := uuid.New()
	service := &testOrganizationService{}
	router := newTestRouter(authdto.Principal{
		UserID:   uuid.New(),
		Role:     auth.RoleOrganizationAdmin,
		TenantID: &tenantID,
	}, service)

	request := httptest.NewRequest(
		http.MethodPatch,
		"/api/v1/organization/users/"+uuid.NewString(),
		strings.NewReader(`{"name":"User","email":"user@example.com","role_code":"SUPER_ADMIN","tenant_id":"`+tenantID.String()+`"}`),
	)
	request.Header.Set("Authorization", "Bearer test-token")
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d; body: %s", recorder.Code, http.StatusBadRequest, recorder.Body.String())
	}
	if service.updateUserCalls != 0 {
		t.Fatal("UpdateUser service was called with client-supplied role or tenant fields")
	}
}
