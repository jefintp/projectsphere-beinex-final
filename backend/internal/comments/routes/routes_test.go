package routes

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"projectsphere/backend/internal/auth"
	authdto "projectsphere/backend/internal/auth/dto"
	"projectsphere/backend/internal/comments/dto"
	"projectsphere/backend/internal/comments/handler"
)

type routeAuthenticator struct {
	principal authdto.Principal
}

func (a routeAuthenticator) Authenticate(context.Context, string) (authdto.Principal, error) {
	return a.principal, nil
}

type routeAuthorizer struct {
	err   error
	calls int
}

func (*routeAuthorizer) CanAccessProject(context.Context, authdto.Principal, uuid.UUID) error {
	return nil
}

func (a *routeAuthorizer) CanAccessTask(context.Context, authdto.Principal, uuid.UUID) error {
	a.calls++
	return a.err
}

type routeCommentService struct {
	listCalls   int
	createCalls int
	principal   authdto.Principal
	taskID      uuid.UUID
	request     dto.CreateCommentRequest
}

func (s *routeCommentService) ListComments(
	_ context.Context,
	principal authdto.Principal,
	taskID uuid.UUID,
) (dto.CommentListResponse, error) {
	s.listCalls++
	s.principal = principal
	s.taskID = taskID
	return dto.CommentListResponse{Comments: []dto.CommentResponse{}}, nil
}

func (s *routeCommentService) CreateComment(
	_ context.Context,
	principal authdto.Principal,
	taskID uuid.UUID,
	request dto.CreateCommentRequest,
) (dto.CommentResponse, error) {
	s.createCalls++
	s.principal = principal
	s.taskID = taskID
	s.request = request
	return dto.CommentResponse{
		ID: uuid.New(), TaskID: taskID, Content: request.Content,
		Author:    dto.CommentAuthor{ID: principal.UserID, Name: "Team Member", Email: "member@example.com"},
		CreatedAt: time.Date(2026, time.July, 1, 10, 0, 0, 0, time.UTC),
	}, nil
}

func newRouteTestRouter(
	principal authdto.Principal,
	service *routeCommentService,
	authorizer *routeAuthorizer,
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

func sendRequest(router *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request.Header.Set("Authorization", "Bearer route-test")
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder
}

func TestAuthorizedTeamMemberCanListAndCreateTaskComments(t *testing.T) {
	tenantID, userID, taskID := uuid.New(), uuid.New(), uuid.New()
	principal := authdto.Principal{UserID: userID, Role: auth.RoleTeamMember, TenantID: &tenantID}
	service := &routeCommentService{}
	authorizer := &routeAuthorizer{}
	router := newRouteTestRouter(principal, service, authorizer)
	path := "/api/v1/tasks/" + taskID.String() + "/comments"

	listResponse := sendRequest(router, http.MethodGet, path, "")
	if listResponse.Code != http.StatusOK || service.listCalls != 1 {
		t.Fatalf("authorized list status/calls = %d/%d, want 200/1; body: %s", listResponse.Code, service.listCalls, listResponse.Body.String())
	}
	if !strings.Contains(listResponse.Body.String(), `"comments":[]`) {
		t.Fatalf("list response has unexpected shape: %s", listResponse.Body.String())
	}

	createResponse := sendRequest(router, http.MethodPost, path, `{"content":"Looks good."}`)
	if createResponse.Code != http.StatusCreated || service.createCalls != 1 {
		t.Fatalf("authorized create status/calls = %d/%d, want 201/1; body: %s", createResponse.Code, service.createCalls, createResponse.Body.String())
	}
	if service.principal.UserID != userID || service.taskID != taskID || service.request.Content != "Looks good." {
		t.Fatalf("comment service received unexpected trusted identity or payload: %+v", service)
	}
	if !strings.Contains(createResponse.Body.String(), `"author":{"id":"`+userID.String()+`"`) {
		t.Fatalf("create response did not associate the authenticated user as author: %s", createResponse.Body.String())
	}
	if authorizer.calls != 2 {
		t.Fatalf("task authorization calls = %d, want 2", authorizer.calls)
	}
}

func TestUnauthorizedTaskCannotListOrCreateComments(t *testing.T) {
	tenantID := uuid.New()
	service := &routeCommentService{}
	authorizer := &routeAuthorizer{err: auth.ErrNotFound}
	router := newRouteTestRouter(authdto.Principal{
		UserID: uuid.New(), Role: auth.RoleTeamMember, TenantID: &tenantID,
	}, service, authorizer)
	path := "/api/v1/tasks/" + uuid.NewString() + "/comments"

	for _, request := range []struct {
		method string
		body   string
	}{
		{method: http.MethodGet},
		{method: http.MethodPost, body: `{"content":"Private comment."}`},
	} {
		response := sendRequest(router, request.method, path, request.body)
		if response.Code != http.StatusNotFound {
			t.Errorf("%s unauthorized comment status = %d, want %d; body: %s", request.method, response.Code, http.StatusNotFound, response.Body.String())
		}
	}
	if service.listCalls != 0 || service.createCalls != 0 {
		t.Fatalf("service reached after task access denial: list=%d create=%d", service.listCalls, service.createCalls)
	}
}

func TestCommentRoutesRejectSuperAdminAndClientAuthorOverride(t *testing.T) {
	service := &routeCommentService{}
	authorizer := &routeAuthorizer{}
	router := newRouteTestRouter(authdto.Principal{
		UserID: uuid.New(), Role: auth.RoleSuperAdmin,
	}, service, authorizer)
	path := "/api/v1/tasks/" + uuid.NewString() + "/comments"
	response := sendRequest(router, http.MethodGet, path, "")
	if response.Code != http.StatusForbidden {
		t.Fatalf("Super Admin comment list status = %d, want %d", response.Code, http.StatusForbidden)
	}
	if authorizer.calls != 0 || service.listCalls != 0 {
		t.Fatal("Super Admin reached comment authorization or service")
	}

	tenantID, userID := uuid.New(), uuid.New()
	router = newRouteTestRouter(authdto.Principal{
		UserID: userID, Role: auth.RoleProjectManager, TenantID: &tenantID,
	}, service, authorizer)
	response = sendRequest(
		router,
		http.MethodPost,
		path,
		`{"content":"Spoofed","author_id":"`+uuid.NewString()+`"}`,
	)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("client-supplied author ID status = %d, want %d", response.Code, http.StatusBadRequest)
	}
	if service.createCalls != 0 {
		t.Fatal("comment creation accepted a client-supplied author ID")
	}
}
