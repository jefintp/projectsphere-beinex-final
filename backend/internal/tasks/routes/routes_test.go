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
	"projectsphere/backend/internal/tasks/dto"
	"projectsphere/backend/internal/tasks/handler"
)

type routeAuthenticator struct {
	principal authdto.Principal
}

func (a routeAuthenticator) Authenticate(context.Context, string) (authdto.Principal, error) {
	return a.principal, nil
}

type routeAuthorizer struct {
	taskErr error
}

func (a routeAuthorizer) CanAccessProject(context.Context, authdto.Principal, uuid.UUID) error {
	return nil
}

func (a routeAuthorizer) CanAccessTask(context.Context, authdto.Principal, uuid.UUID) error {
	return a.taskErr
}

type routeTaskService struct {
	createCalls       int
	updateCalls       int
	statusUpdateCalls int
}

func (s *routeTaskService) CreateTask(
	context.Context,
	authdto.Principal,
	dto.CreateTaskRequest,
) (dto.TaskResponse, error) {
	s.createCalls++
	return dto.TaskResponse{}, nil
}

func (*routeTaskService) ListTasks(
	context.Context,
	authdto.Principal,
	dto.TaskListQuery,
) (dto.TaskListResponse, error) {
	return dto.TaskListResponse{}, nil
}

func (*routeTaskService) GetTask(context.Context, authdto.Principal, uuid.UUID) (dto.TaskResponse, error) {
	return dto.TaskResponse{}, nil
}

func (s *routeTaskService) UpdateTask(
	context.Context,
	authdto.Principal,
	uuid.UUID,
	dto.UpdateTaskRequest,
) (dto.TaskResponse, error) {
	s.updateCalls++
	return dto.TaskResponse{}, nil
}

func (*routeTaskService) DeleteTask(context.Context, authdto.Principal, uuid.UUID) error {
	return nil
}

func (*routeTaskService) AssignTask(
	context.Context,
	authdto.Principal,
	uuid.UUID,
	dto.AssignTaskRequest,
) (dto.TaskResponse, error) {
	return dto.TaskResponse{}, nil
}

func (s *routeTaskService) UpdateTaskStatus(
	context.Context,
	authdto.Principal,
	uuid.UUID,
	dto.UpdateTaskStatusRequest,
) (dto.TaskResponse, error) {
	s.statusUpdateCalls++
	return dto.TaskResponse{}, nil
}

func newRouteTestRouter(
	principal authdto.Principal,
	service *routeTaskService,
	authorizer routeAuthorizer,
) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	Register(
		router,
		handler.New(service),
		routeAuthenticator{principal: principal},
		authorizer,
	)
	return router
}

func sendTaskRouteRequest(router *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request.Header.Set("Authorization", "Bearer route-test")
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder
}

func TestTeamMemberCannotCreateOrEditTasksButCanRequestStatusUpdate(t *testing.T) {
	tenantID := uuid.New()
	service := &routeTaskService{}
	router := newRouteTestRouter(authdto.Principal{
		UserID: uuid.New(), Role: auth.RoleTeamMember, TenantID: &tenantID,
	}, service, routeAuthorizer{})
	taskID := uuid.New()

	createResponse := sendTaskRouteRequest(router, http.MethodPost, "/api/v1/tasks", `{"project_id":"`+uuid.NewString()+`","title":"Task"}`)
	if createResponse.Code != http.StatusForbidden {
		t.Fatalf("Team Member create status = %d, want %d", createResponse.Code, http.StatusForbidden)
	}
	updateResponse := sendTaskRouteRequest(
		router,
		http.MethodPut,
		"/api/v1/tasks/"+taskID.String(),
		`{"title":"Task","description":"","priority":"LOW"}`,
	)
	if updateResponse.Code != http.StatusForbidden {
		t.Fatalf("Team Member task edit status = %d, want %d", updateResponse.Code, http.StatusForbidden)
	}
	statusResponse := sendTaskRouteRequest(
		router,
		http.MethodPatch,
		"/api/v1/tasks/"+taskID.String()+"/status",
		`{"status":"IN_PROGRESS"}`,
	)
	if statusResponse.Code != http.StatusOK || service.statusUpdateCalls != 1 {
		t.Fatalf("Team Member status route status/calls = %d/%d, want 200/1", statusResponse.Code, service.statusUpdateCalls)
	}
	if service.createCalls != 0 || service.updateCalls != 0 {
		t.Fatalf("Team Member reached prohibited service methods: create=%d update=%d", service.createCalls, service.updateCalls)
	}
}

func TestTaskRoutesRejectSuperAdminAndClientTenantOverrides(t *testing.T) {
	service := &routeTaskService{}
	router := newRouteTestRouter(authdto.Principal{
		UserID: uuid.New(), Role: auth.RoleSuperAdmin,
	}, service, routeAuthorizer{})
	response := sendTaskRouteRequest(router, http.MethodGet, "/api/v1/tasks", "")
	if response.Code != http.StatusForbidden {
		t.Fatalf("Super Admin task list status = %d, want %d", response.Code, http.StatusForbidden)
	}

	tenantID := uuid.New()
	router = newRouteTestRouter(authdto.Principal{
		UserID: uuid.New(), Role: auth.RoleProjectManager, TenantID: &tenantID,
	}, service, routeAuthorizer{})
	response = sendTaskRouteRequest(
		router,
		http.MethodPost,
		"/api/v1/tasks",
		`{"project_id":"`+uuid.NewString()+`","title":"Task","tenant_id":"`+uuid.NewString()+`"}`,
	)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("client tenant override status = %d, want %d; body: %s", response.Code, http.StatusBadRequest, response.Body.String())
	}
	if service.createCalls != 0 {
		t.Fatal("task creation was called with a client-supplied tenant ID")
	}
}

func TestTaskAccessMiddlewareHidesCrossTenantResources(t *testing.T) {
	tenantID := uuid.New()
	service := &routeTaskService{}
	router := newRouteTestRouter(authdto.Principal{
		UserID: uuid.New(), Role: auth.RoleProjectManager, TenantID: &tenantID,
	}, service, routeAuthorizer{taskErr: auth.ErrNotFound})
	response := sendTaskRouteRequest(router, http.MethodGet, "/api/v1/tasks/"+uuid.NewString(), "")
	if response.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant task status = %d, want %d", response.Code, http.StatusNotFound)
	}
}
