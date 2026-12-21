package routes

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"projectsphere/backend/internal/attachments/dto"
	"projectsphere/backend/internal/attachments/handler"
	"projectsphere/backend/internal/attachments/service"
	"projectsphere/backend/internal/auth"
	authdto "projectsphere/backend/internal/auth/dto"
)

type routeAuthenticator struct {
	principal authdto.Principal
}

func (a routeAuthenticator) Authenticate(context.Context, string) (authdto.Principal, error) {
	return a.principal, nil
}

type routeAuthorizer struct {
	err error
}

func (*routeAuthorizer) CanAccessProject(context.Context, authdto.Principal, uuid.UUID) error {
	return nil
}

func (a *routeAuthorizer) CanAccessTask(context.Context, authdto.Principal, uuid.UUID) error {
	return a.err
}

type routeAttachmentService struct {
	attachment    dto.AttachmentResponse
	content       []byte
	listCalls     int
	uploadCalls   int
	downloadCalls int
	principal     authdto.Principal
	taskID        uuid.UUID
	filename      string
}

func (s *routeAttachmentService) ListAttachments(
	_ context.Context,
	principal authdto.Principal,
	taskID uuid.UUID,
) (dto.AttachmentListResponse, error) {
	s.listCalls++
	s.principal, s.taskID = principal, taskID
	return dto.AttachmentListResponse{Attachments: []dto.AttachmentResponse{s.attachment}}, nil
}

func (s *routeAttachmentService) UploadAttachment(
	_ context.Context,
	principal authdto.Principal,
	taskID uuid.UUID,
	filename string,
	content io.Reader,
) (dto.AttachmentResponse, error) {
	s.uploadCalls++
	s.principal, s.taskID, s.filename = principal, taskID, filename
	var err error
	s.content, err = io.ReadAll(content)
	return s.attachment, err
}

func (s *routeAttachmentService) DownloadAttachment(
	_ context.Context,
	principal authdto.Principal,
	taskID uuid.UUID,
	attachmentID uuid.UUID,
) (service.Download, error) {
	s.downloadCalls++
	s.principal, s.taskID = principal, taskID
	if attachmentID != s.attachment.ID {
		return service.Download{}, auth.ErrNotFound
	}
	return service.Download{
		Attachment: s.attachment,
		Content:    io.NopCloser(bytes.NewReader(s.content)),
	}, nil
}

func newRouteTestRouter(
	principal authdto.Principal,
	attachmentService *routeAttachmentService,
	authorizer *routeAuthorizer,
) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	Register(
		router,
		handler.New(attachmentService, 1024),
		routeAuthenticator{principal: principal},
		authorizer,
	)
	return router
}

func TestAuthorizedTaskMemberCanUploadListAndDownload(t *testing.T) {
	tenantID, userID, taskID, attachmentID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	principal := authdto.Principal{UserID: userID, Role: auth.RoleTeamMember, TenantID: &tenantID}
	expected := dto.AttachmentResponse{
		ID: attachmentID, TaskID: taskID, OriginalFilename: "notes.txt",
		ContentType: "text/plain", SizeBytes: 15,
		UploadedBy: dto.UploaderResponse{ID: userID, Name: "Team Member", Email: "member@example.test"},
		CreatedAt:  time.Date(2026, time.July, 1, 10, 0, 0, 0, time.UTC),
	}
	service := &routeAttachmentService{attachment: expected, content: []byte("private notes!!")}
	authorizer := &routeAuthorizer{}
	router := newRouteTestRouter(principal, service, authorizer)
	path := "/api/v1/tasks/" + taskID.String() + "/attachments"

	listResponse := sendRequest(router, http.MethodGet, path, nil)
	if listResponse.Code != http.StatusOK || service.listCalls != 1 {
		t.Fatalf("list status/calls = %d/%d, want 200/1; body: %s", listResponse.Code, service.listCalls, listResponse.Body.String())
	}
	if strings.Contains(listResponse.Body.String(), "storage_path") || strings.Contains(listResponse.Body.String(), "private") {
		t.Fatalf("attachment list exposed storage details: %s", listResponse.Body.String())
	}

	uploadResponse := sendMultipart(t, router, path, "../../notes.txt", []byte("private notes!!"))
	if uploadResponse.Code != http.StatusCreated || service.uploadCalls != 1 {
		t.Fatalf("upload status/calls = %d/%d, want 201/1; body: %s", uploadResponse.Code, service.uploadCalls, uploadResponse.Body.String())
	}
	if service.principal.UserID != userID || service.taskID != taskID || service.filename == "" ||
		string(service.content) != "private notes!!" {
		t.Fatalf("upload service received unexpected trusted identity or file: %+v", service)
	}
	if strings.Contains(uploadResponse.Body.String(), "storage_path") {
		t.Fatalf("upload response exposed storage path: %s", uploadResponse.Body.String())
	}

	downloadResponse := sendRequest(
		router,
		http.MethodGet,
		path+"/"+attachmentID.String(),
		nil,
	)
	if downloadResponse.Code != http.StatusOK || service.downloadCalls != 1 {
		t.Fatalf("download status/calls = %d/%d, want 200/1; body: %s", downloadResponse.Code, service.downloadCalls, downloadResponse.Body.String())
	}
	if downloadResponse.Body.String() != "private notes!!" ||
		downloadResponse.Header().Get("Content-Type") != "text/plain" ||
		downloadResponse.Header().Get("X-Content-Type-Options") != "nosniff" ||
		!strings.Contains(downloadResponse.Header().Get("Content-Disposition"), "attachment") {
		t.Fatalf("download response did not safely stream the file: headers=%v body=%q", downloadResponse.Header(), downloadResponse.Body.String())
	}
}

func TestUnauthorizedTaskCannotUploadListOrDownloadAttachments(t *testing.T) {
	tenantID := uuid.New()
	attachmentID := uuid.New()
	service := &routeAttachmentService{attachment: dto.AttachmentResponse{ID: attachmentID}}
	router := newRouteTestRouter(
		authdto.Principal{UserID: uuid.New(), Role: auth.RoleTeamMember, TenantID: &tenantID},
		service,
		&routeAuthorizer{err: auth.ErrNotFound},
	)
	path := "/api/v1/tasks/" + uuid.NewString() + "/attachments"

	for _, response := range []*httptest.ResponseRecorder{
		sendRequest(router, http.MethodGet, path, nil),
		sendMultipart(t, router, path, "private.txt", []byte("secret")),
		sendRequest(router, http.MethodGet, path+"/"+attachmentID.String(), nil),
	} {
		if response.Code != http.StatusNotFound {
			t.Errorf("unauthorized attachment status = %d, want %d; body: %s", response.Code, http.StatusNotFound, response.Body.String())
		}
	}
	if service.listCalls != 0 || service.uploadCalls != 0 || service.downloadCalls != 0 {
		t.Fatalf("service reached after task access denial: list=%d upload=%d download=%d",
			service.listCalls, service.uploadCalls, service.downloadCalls)
	}
}

func TestAttachmentRoutesRejectSuperAdminAndUnexpectedMultipartFields(t *testing.T) {
	service := &routeAttachmentService{}
	router := newRouteTestRouter(
		authdto.Principal{UserID: uuid.New(), Role: auth.RoleSuperAdmin},
		service,
		&routeAuthorizer{},
	)
	path := "/api/v1/tasks/" + uuid.NewString() + "/attachments"
	if response := sendRequest(router, http.MethodGet, path, nil); response.Code != http.StatusForbidden {
		t.Fatalf("Super Admin attachment list status = %d, want 403", response.Code)
	}

	tenantID := uuid.New()
	router = newRouteTestRouter(
		authdto.Principal{UserID: uuid.New(), Role: auth.RoleProjectManager, TenantID: &tenantID},
		service,
		&routeAuthorizer{},
	)
	response := sendMultipartWithExtraField(t, router, path, "file.txt", []byte("content"))
	if response.Code != http.StatusBadRequest {
		t.Fatalf("unexpected multipart field status = %d, want 400; body: %s", response.Code, response.Body.String())
	}
	if service.uploadCalls != 0 {
		t.Fatal("upload service accepted unexpected multipart fields")
	}
}

func sendRequest(router *gin.Engine, method, path string, body []byte) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, bytes.NewReader(body))
	request.Header.Set("Authorization", "Bearer route-test")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder
}

func sendMultipart(
	t *testing.T,
	router *gin.Engine,
	path string,
	filename string,
	content []byte,
) *httptest.ResponseRecorder {
	t.Helper()
	return sendMultipartRequest(t, router, path, filename, content, false)
}

func sendMultipartWithExtraField(
	t *testing.T,
	router *gin.Engine,
	path string,
	filename string,
	content []byte,
) *httptest.ResponseRecorder {
	t.Helper()
	return sendMultipartRequest(t, router, path, filename, content, true)
}

func sendMultipartRequest(
	t *testing.T,
	router *gin.Engine,
	path string,
	filename string,
	content []byte,
	includeExtraField bool,
) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	file, err := writer.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("create multipart file: %v", err)
	}
	if _, err := file.Write(content); err != nil {
		t.Fatalf("write multipart file: %v", err)
	}
	if includeExtraField {
		if err := writer.WriteField("tenant_id", uuid.NewString()); err != nil {
			t.Fatalf("write unexpected multipart field: %v", err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, path, &body)
	request.Header.Set("Authorization", "Bearer route-test")
	request.Header.Set("Content-Type", writer.FormDataContentType())
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder
}
