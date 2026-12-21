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
	"projectsphere/backend/internal/projects/dto"
	"projectsphere/backend/internal/projects/handler"
)

type testAuthenticator struct {
	principal authdto.Principal
}

func (a testAuthenticator) Authenticate(context.Context, string) (authdto.Principal, error) {
	return a.principal, nil
}

type testResourceAuthorizer struct {
	projectError error
}

func (a testResourceAuthorizer) CanAccessProject(context.Context, authdto.Principal, uuid.UUID) error {
	return a.projectError
}

func (testResourceAuthorizer) CanAccessTask(context.Context, authdto.Principal, uuid.UUID) error {
	return nil
}

type testProjectService struct {
	createCalls int
	getCalls    int
}

func (s *testProjectService) CreateProject(
	_ context.Context,
	principal authdto.Principal,
	_ dto.CreateProjectRequest,
) (dto.ProjectResponse, error) {
	s.createCalls++
	return dto.ProjectResponse{TenantID: *principal.TenantID}, nil
}

func (*testProjectService) ListProjects(
	context.Context,
	authdto.Principal,
	dto.ProjectListQuery,
) (dto.ProjectListResponse, error) {
	return dto.ProjectListResponse{}, nil
}

func (s *testProjectService) GetProject(
	_ context.Context,
	_ authdto.Principal,
	projectID uuid.UUID,
) (dto.ProjectResponse, error) {
	s.getCalls++
	return dto.ProjectResponse{ID: projectID}, nil
}

func (*testProjectService) UpdateProject(
	context.Context,
	authdto.Principal,
	uuid.UUID,
	dto.UpdateProjectRequest,
) (dto.ProjectResponse, error) {
	return dto.ProjectResponse{}, nil
}

func (*testProjectService) ArchiveProject(context.Context, authdto.Principal, uuid.UUID) error {
	return nil
}

func (*testProjectService) ListMembers(
	context.Context,
	authdto.Principal,
	uuid.UUID,
	int,
	int,
) (dto.ProjectMemberListResponse, error) {
	return dto.ProjectMemberListResponse{}, nil
}

func (*testProjectService) ListEligibleMembers(
	context.Context,
	authdto.Principal,
	uuid.UUID,
	dto.EligibleMembersQuery,
) (dto.EligibleMemberListResponse, error) {
	return dto.EligibleMemberListResponse{}, nil
}

func (*testProjectService) AddMember(
	context.Context,
	authdto.Principal,
	uuid.UUID,
	dto.AddProjectMemberRequest,
) (dto.ProjectMemberResponse, error) {
	return dto.ProjectMemberResponse{}, nil
}

func (*testProjectService) RemoveMember(context.Context, authdto.Principal, uuid.UUID, uuid.UUID) error {
	return nil
}

func newTestRouter(
	principal authdto.Principal,
	service *testProjectService,
	authorizer testResourceAuthorizer,
) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	Register(router, handler.New(service), testAuthenticator{principal: principal}, authorizer)
	return router
}

func TestProjectManagerCanReachProjectCreationRoute(t *testing.T) {
	tenantID := uuid.New()
	service := &testProjectService{}
	router := newTestRouter(authdto.Principal{
		UserID: uuid.New(), Role: auth.RoleProjectManager, TenantID: &tenantID,
	}, service, testResourceAuthorizer{})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/projects", strings.NewReader(`{"name":"Project"}`))
	request.Header.Set("Authorization", "Bearer test-token")
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body: %s", recorder.Code, http.StatusCreated, recorder.Body.String())
	}
	if service.createCalls != 1 {
		t.Fatalf("CreateProject calls = %d, want 1", service.createCalls)
	}
}

func TestProjectCreationRejectsClientTenantID(t *testing.T) {
	tenantID := uuid.New()
	service := &testProjectService{}
	router := newTestRouter(authdto.Principal{
		UserID: uuid.New(), Role: auth.RoleOrganizationAdmin, TenantID: &tenantID,
	}, service, testResourceAuthorizer{})
	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/projects",
		strings.NewReader(`{"name":"Project","tenant_id":"`+uuid.NewString()+`"}`),
	)
	request.Header.Set("Authorization", "Bearer test-token")
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d; body: %s", recorder.Code, http.StatusBadRequest, recorder.Body.String())
	}
	if service.createCalls != 0 {
		t.Fatal("CreateProject was called with a client-supplied tenant ID")
	}
}

func TestTeamMemberCanReadAuthorizedProject(t *testing.T) {
	tenantID := uuid.New()
	service := &testProjectService{}
	router := newTestRouter(authdto.Principal{
		UserID: uuid.New(), Role: auth.RoleTeamMember, TenantID: &tenantID,
	}, service, testResourceAuthorizer{})
	projectID := uuid.New()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/projects/"+projectID.String(), nil)
	request.Header.Set("Authorization", "Bearer test-token")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if service.getCalls != 1 {
		t.Fatalf("GetProject calls = %d, want 1", service.getCalls)
	}
}

func TestCrossTenantProjectAccessIsRejectedByMiddleware(t *testing.T) {
	tenantID := uuid.New()
	service := &testProjectService{}
	router := newTestRouter(authdto.Principal{
		UserID: uuid.New(), Role: auth.RoleProjectManager, TenantID: &tenantID,
	}, service, testResourceAuthorizer{projectError: auth.ErrNotFound})
	request := httptest.NewRequest(http.MethodGet, "/api/v1/projects/"+uuid.NewString(), nil)
	request.Header.Set("Authorization", "Bearer test-token")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d; body: %s", recorder.Code, http.StatusNotFound, recorder.Body.String())
	}
	if service.getCalls != 0 {
		t.Fatal("GetProject was called after cross-tenant access was denied")
	}
}
