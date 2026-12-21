package service

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"projectsphere/backend/ent"
	"projectsphere/backend/ent/notification"
	"projectsphere/backend/internal/auth"
	authdto "projectsphere/backend/internal/auth/dto"
	"projectsphere/backend/internal/notifications/dto"
)

type fakeNotificationRepository struct {
	listCalls    int
	markCalls    int
	markAllCalls int
	offset       int
	limit        int
	items        []*ent.Notification
	total        int
	unread       int
}

func (r *fakeNotificationRepository) ListForUser(
	_ context.Context,
	_, _ uuid.UUID,
	offset, limit int,
) ([]*ent.Notification, int, int, error) {
	r.listCalls++
	r.offset = offset
	r.limit = limit
	return r.items, r.total, r.unread, nil
}

func (r *fakeNotificationRepository) MarkRead(
	_ context.Context,
	_, _, notificationID uuid.UUID,
) (*ent.Notification, error) {
	r.markCalls++
	return &ent.Notification{ID: notificationID, IsRead: true}, nil
}

func (r *fakeNotificationRepository) MarkAllRead(context.Context, uuid.UUID, uuid.UUID) (int, error) {
	r.markAllCalls++
	return 3, nil
}

func TestListNotificationsUsesAuthenticatedScopeAndDefaults(t *testing.T) {
	tenantID, userID, taskID := uuid.New(), uuid.New(), uuid.New()
	repo := &fakeNotificationRepository{
		items: []*ent.Notification{{
			ID: uuid.New(), EventType: notification.EventTypeTASK_ASSIGNED,
			Message: "A task was assigned to you.", TaskID: &taskID, CreatedAt: time.Now().UTC(),
		}},
		total: 9, unread: 4,
	}
	service := New(repo)

	response, err := service.List(context.Background(), authdto.Principal{
		UserID: userID, Role: auth.RoleTeamMember, TenantID: &tenantID,
	}, dto.ListQuery{})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if repo.listCalls != 1 || repo.offset != 0 || repo.limit != dto.DefaultPageSize {
		t.Fatalf("repository scope = calls %d, offset %d, limit %d", repo.listCalls, repo.offset, repo.limit)
	}
	if response.Total != 9 || response.UnreadCount != 4 || response.Page != 1 || response.PageSize != dto.DefaultPageSize {
		t.Fatalf("unexpected list metadata: %+v", response)
	}
	if len(response.Notifications) != 1 || response.Notifications[0].TaskID == nil ||
		*response.Notifications[0].TaskID != taskID {
		t.Fatalf("notification resource was not returned: %+v", response.Notifications)
	}
}

func TestListNotificationsRejectsSuperAdminWithoutRepositoryAccess(t *testing.T) {
	repo := &fakeNotificationRepository{}
	service := New(repo)
	tenantID := uuid.New()

	_, err := service.List(context.Background(), authdto.Principal{
		UserID: uuid.New(), Role: auth.RoleSuperAdmin, TenantID: &tenantID,
	}, dto.ListQuery{})
	if err != auth.ErrForbidden {
		t.Fatalf("List() error = %v, want forbidden", err)
	}
	if repo.listCalls != 0 {
		t.Fatal("repository was called for a platform-level role")
	}
}

func TestListNotificationsRejectsInvalidPageBeforeRepositoryAccess(t *testing.T) {
	repo := &fakeNotificationRepository{}
	service := New(repo)
	tenantID := uuid.New()

	_, err := service.List(context.Background(), authdto.Principal{
		UserID: uuid.New(), Role: auth.RoleOrganizationAdmin, TenantID: &tenantID,
	}, dto.ListQuery{Page: 1, PageSize: dto.MaxPageSize + 1})
	if err != auth.ErrInvalidRequest {
		t.Fatalf("List() error = %v, want invalid request", err)
	}
	if repo.listCalls != 0 {
		t.Fatal("repository was called with invalid pagination")
	}
}
