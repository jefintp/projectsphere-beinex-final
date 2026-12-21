package service

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"projectsphere/backend/ent"
	"projectsphere/backend/internal/auth"
	authdto "projectsphere/backend/internal/auth/dto"
	"projectsphere/backend/internal/comments/dto"
	"projectsphere/backend/internal/comments/repository"
)

type fakeCommentRepository struct {
	listCalls   int
	createCalls int
	tenantID    uuid.UUID
	userID      uuid.UUID
	taskID      uuid.UUID
	content     string
	records     []*repository.CommentRecord
	record      *repository.CommentRecord
}

func (r *fakeCommentRepository) ListComments(
	_ context.Context,
	tenantID uuid.UUID,
	taskID uuid.UUID,
) ([]*repository.CommentRecord, error) {
	r.listCalls++
	r.tenantID = tenantID
	r.taskID = taskID
	return r.records, nil
}

func (r *fakeCommentRepository) CreateComment(
	_ context.Context,
	tenantID uuid.UUID,
	userID uuid.UUID,
	taskID uuid.UUID,
	content string,
) (*repository.CommentRecord, error) {
	r.createCalls++
	r.tenantID = tenantID
	r.userID = userID
	r.taskID = taskID
	r.content = content
	return r.record, nil
}

type fakeCommentAuthorizer struct {
	err       error
	calls     int
	principal authdto.Principal
	taskID    uuid.UUID
}

func (a *fakeCommentAuthorizer) CanAccessTask(
	_ context.Context,
	principal authdto.Principal,
	taskID uuid.UUID,
) error {
	a.calls++
	a.principal = principal
	a.taskID = taskID
	return a.err
}

func TestCreateCommentUsesAuthenticatedTenantAndAuthor(t *testing.T) {
	tenantID, userID, taskID := uuid.New(), uuid.New(), uuid.New()
	now := time.Date(2026, time.July, 1, 10, 0, 0, 0, time.UTC)
	record := &repository.CommentRecord{
		Comment: &ent.Comment{ID: uuid.New(), TaskID: taskID, Content: "Review complete.", CreatedAt: now},
		Author:  &ent.User{ID: userID, Name: "Alex Morgan", Email: "alex@example.com"},
	}
	repo := &fakeCommentRepository{record: record}
	authorizer := &fakeCommentAuthorizer{}
	service := New(repo, authorizer)
	principal := authdto.Principal{UserID: userID, Role: auth.RoleTeamMember, TenantID: &tenantID}

	response, err := service.CreateComment(
		context.Background(),
		principal,
		taskID,
		dto.CreateCommentRequest{Content: "  Review complete.  "},
	)
	if err != nil {
		t.Fatalf("CreateComment() error = %v", err)
	}
	if repo.createCalls != 1 || repo.tenantID != tenantID || repo.userID != userID ||
		repo.taskID != taskID || repo.content != "Review complete." {
		t.Fatalf("repository received unexpected tenant, author, task, or content: %+v", repo)
	}
	if authorizer.calls != 1 || authorizer.taskID != taskID || authorizer.principal.UserID != userID {
		t.Fatalf("task authorization was not checked for the authenticated principal: %+v", authorizer)
	}
	if response.Author.ID != userID || response.Content != "Review complete." || !response.CreatedAt.Equal(now) {
		t.Fatalf("unexpected comment response: %+v", response)
	}
}

func TestListCommentsScopesTaskToAuthenticatedTenant(t *testing.T) {
	tenantID, userID, taskID := uuid.New(), uuid.New(), uuid.New()
	record := &repository.CommentRecord{
		Comment: &ent.Comment{ID: uuid.New(), TaskID: taskID, Content: "Visible to this user."},
		Author:  &ent.User{ID: uuid.New(), Name: "Author", Email: "author@example.com"},
	}
	repo := &fakeCommentRepository{records: []*repository.CommentRecord{record}}
	authorizer := &fakeCommentAuthorizer{}
	service := New(repo, authorizer)

	response, err := service.ListComments(context.Background(), authdto.Principal{
		UserID: userID, Role: auth.RoleProjectManager, TenantID: &tenantID,
	}, taskID)
	if err != nil {
		t.Fatalf("ListComments() error = %v", err)
	}
	if repo.listCalls != 1 || repo.tenantID != tenantID || repo.taskID != taskID {
		t.Fatalf("comment list was not tenant/task scoped: %+v", repo)
	}
	if len(response.Comments) != 1 || response.Comments[0].Content != "Visible to this user." {
		t.Fatalf("unexpected comment list response: %+v", response)
	}
}

func TestUnauthorizedTaskAccessStopsBeforeCommentRepository(t *testing.T) {
	tenantID, userID, taskID := uuid.New(), uuid.New(), uuid.New()
	repo := &fakeCommentRepository{}
	authorizer := &fakeCommentAuthorizer{err: auth.ErrNotFound}
	service := New(repo, authorizer)
	principal := authdto.Principal{UserID: userID, Role: auth.RoleTeamMember, TenantID: &tenantID}

	_, listErr := service.ListComments(context.Background(), principal, taskID)
	_, createErr := service.CreateComment(
		context.Background(),
		principal,
		taskID,
		dto.CreateCommentRequest{Content: "Should not be stored."},
	)
	if listErr != auth.ErrNotFound || createErr != auth.ErrNotFound {
		t.Fatalf("unauthorized comment access errors = (%v, %v), want not found", listErr, createErr)
	}
	if repo.listCalls != 0 || repo.createCalls != 0 {
		t.Fatalf("repository accessed after task authorization failed: list=%d create=%d", repo.listCalls, repo.createCalls)
	}
}

func TestSuperAdminCannotAccessTaskComments(t *testing.T) {
	repo := &fakeCommentRepository{}
	authorizer := &fakeCommentAuthorizer{}
	service := New(repo, authorizer)

	_, err := service.ListComments(context.Background(), authdto.Principal{
		UserID: uuid.New(), Role: auth.RoleSuperAdmin,
	}, uuid.New())
	if err != auth.ErrForbidden {
		t.Fatalf("ListComments() error = %v, want forbidden", err)
	}
	if authorizer.calls != 0 || repo.listCalls != 0 {
		t.Fatal("Super Admin reached comment authorization or repository without tenant context")
	}
}
