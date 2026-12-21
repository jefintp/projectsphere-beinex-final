package service

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"projectsphere/backend/ent"
	"projectsphere/backend/internal/attachments/repository"
	"projectsphere/backend/internal/attachments/storage"
	"projectsphere/backend/internal/auth"
	authdto "projectsphere/backend/internal/auth/dto"
)

type serviceAuthorizer struct {
	err       error
	calls     int
	principal authdto.Principal
	taskID    uuid.UUID
}

func (a *serviceAuthorizer) CanAccessTask(
	_ context.Context,
	principal authdto.Principal,
	taskID uuid.UUID,
) error {
	a.calls++
	a.principal, a.taskID = principal, taskID
	return a.err
}

type serviceRepository struct {
	record      *repository.AttachmentRecord
	createCalls int
	listCalls   int
	getCalls    int
	tenantID    uuid.UUID
	userID      uuid.UUID
	taskID      uuid.UUID
	filename    string
	contentType string
	size        int64
	storageKey  string
}

func (r *serviceRepository) ListAttachments(
	_ context.Context,
	tenantID uuid.UUID,
	taskID uuid.UUID,
) ([]*repository.AttachmentRecord, error) {
	r.listCalls++
	r.tenantID, r.taskID = tenantID, taskID
	return []*repository.AttachmentRecord{r.record}, nil
}

func (r *serviceRepository) CreateAttachment(
	_ context.Context,
	tenantID uuid.UUID,
	userID uuid.UUID,
	taskID uuid.UUID,
	filename string,
	contentType string,
	size int64,
	storageKey string,
) (*repository.AttachmentRecord, error) {
	r.createCalls++
	r.tenantID, r.userID, r.taskID = tenantID, userID, taskID
	r.filename, r.contentType, r.size, r.storageKey = filename, contentType, size, storageKey
	r.record = &repository.AttachmentRecord{
		Attachment: &ent.Attachment{
			ID: uuid.New(), TaskID: taskID, OriginalFilename: filename,
			ContentType: contentType, SizeBytes: size, StoragePath: storageKey,
			CreatedAt: time.Date(2026, time.July, 1, 10, 0, 0, 0, time.UTC),
		},
		Uploader: &ent.User{ID: userID, Name: "Team Member", Email: "member@example.test"},
	}
	return r.record, nil
}

func (r *serviceRepository) GetAttachment(
	_ context.Context,
	tenantID uuid.UUID,
	taskID uuid.UUID,
	attachmentID uuid.UUID,
) (*repository.AttachmentRecord, error) {
	r.getCalls++
	r.tenantID, r.taskID = tenantID, taskID
	if r.record == nil || r.record.Attachment.ID != attachmentID {
		return nil, auth.ErrNotFound
	}
	return r.record, nil
}

func TestUploadListAndDownloadUseAuthenticatedTenantAndUploader(t *testing.T) {
	tenantID, userID, taskID := uuid.New(), uuid.New(), uuid.New()
	principal := authdto.Principal{UserID: userID, Role: auth.RoleTeamMember, TenantID: &tenantID}
	fileStorage, err := storage.NewLocal(filepath.Join(t.TempDir(), "attachments"))
	if err != nil {
		t.Fatalf("create local storage: %v", err)
	}
	repository := &serviceRepository{}
	authorizer := &serviceAuthorizer{}
	service := New(repository, authorizer, fileStorage, 1024, map[string]struct{}{"text/plain": {}})
	content := "Safe attachment contents."

	uploaded, err := service.UploadAttachment(
		context.Background(),
		principal,
		taskID,
		`..\..\private.txt`,
		strings.NewReader(content),
	)
	if err != nil {
		t.Fatalf("upload attachment: %v", err)
	}
	if uploaded.OriginalFilename != "private.txt" ||
		uploaded.ContentType != "text/plain" ||
		uploaded.SizeBytes != int64(len(content)) ||
		uploaded.UploadedBy.ID != userID {
		t.Fatalf("uploaded attachment response = %+v", uploaded)
	}
	if repository.tenantID != tenantID || repository.userID != userID ||
		repository.taskID != taskID || repository.filename != "private.txt" ||
		repository.storageKey != repository.record.Attachment.StoragePath {
		t.Fatalf("repository received client-supplied identity or unsafe metadata: %+v", repository)
	}

	list, err := service.ListAttachments(context.Background(), principal, taskID)
	if err != nil {
		t.Fatalf("list attachments: %v", err)
	}
	if len(list.Attachments) != 1 || list.Attachments[0].ID != uploaded.ID {
		t.Fatalf("attachment list = %+v", list)
	}

	download, err := service.DownloadAttachment(context.Background(), principal, taskID, uploaded.ID)
	if err != nil {
		t.Fatalf("download attachment: %v", err)
	}
	defer func() {
		if err := download.Content.Close(); err != nil {
			t.Errorf("close downloaded content: %v", err)
		}
	}()
	downloadedContent, err := io.ReadAll(download.Content)
	if err != nil {
		t.Fatalf("read downloaded content: %v", err)
	}
	if string(downloadedContent) != content || download.Attachment.ID != uploaded.ID {
		t.Fatalf("downloaded attachment content/metadata = %q / %+v", downloadedContent, download.Attachment)
	}
	if authorizer.calls != 3 || authorizer.principal.UserID != userID || authorizer.taskID != taskID {
		t.Fatalf("task authorization did not use authenticated identity: %+v", authorizer)
	}
}

func TestUploadRejectsOversizeDisallowedAndUnauthorizedFiles(t *testing.T) {
	tenantID, userID, taskID := uuid.New(), uuid.New(), uuid.New()
	principal := authdto.Principal{UserID: userID, Role: auth.RoleProjectManager, TenantID: &tenantID}
	root := filepath.Join(t.TempDir(), "attachments")
	fileStorage, err := storage.NewLocal(root)
	if err != nil {
		t.Fatalf("create local storage: %v", err)
	}
	repository := &serviceRepository{}
	authorizer := &serviceAuthorizer{}
	service := New(repository, authorizer, fileStorage, 20, map[string]struct{}{"text/plain": {}})

	if _, err := service.UploadAttachment(
		context.Background(),
		principal,
		taskID,
		"large.txt",
		strings.NewReader("123456789012345678901"),
	); !isAuthError(err, auth.ErrPayloadTooLarge) {
		t.Fatalf("oversized upload error = %v, want payload too large", err)
	}
	if _, err := service.UploadAttachment(
		context.Background(), principal, taskID, "page.html", strings.NewReader("<!doctype html>"),
	); !isAuthError(err, auth.ErrUnsupportedMediaType) {
		t.Fatalf("disallowed media type error = %v, want unsupported media type", err)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatalf("read attachment directory: %v", err)
	}
	if len(entries) != 0 || repository.createCalls != 0 {
		t.Fatalf("rejected uploads left files or metadata: files=%d metadata=%d", len(entries), repository.createCalls)
	}

	authorizer.err = auth.ErrNotFound
	if _, err := service.UploadAttachment(
		context.Background(), principal, taskID, "private.txt", strings.NewReader("private"),
	); !isAuthError(err, auth.ErrNotFound) {
		t.Fatalf("unauthorized upload error = %v, want not found", err)
	}
	if repository.createCalls != 0 {
		t.Fatal("unauthorized upload reached the repository")
	}
}

func isAuthError(err error, expected *auth.Error) bool {
	var authError *auth.Error
	return errors.As(err, &authError) && authError.Code == expected.Code
}
