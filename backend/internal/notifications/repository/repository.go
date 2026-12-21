package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"projectsphere/backend/ent"
	"projectsphere/backend/ent/membership"
	notificationmodel "projectsphere/backend/ent/notification"
	"projectsphere/backend/ent/predicate"
	"projectsphere/backend/ent/tenant"
	"projectsphere/backend/ent/user"
	"projectsphere/backend/internal/auth"
)

type Repository struct {
	client *ent.Client
}

func New(client *ent.Client) *Repository {
	return &Repository{client: client}
}

func (r *Repository) ListForUser(
	ctx context.Context,
	tenantID, userID uuid.UUID,
	offset, limit int,
) ([]*ent.Notification, int, int, error) {
	if err := r.requireActiveTenant(ctx, tenantID); err != nil {
		return nil, 0, 0, err
	}
	query := r.userNotifications(tenantID, userID)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, 0, fmt.Errorf("count user notifications: %w", err)
	}
	unreadCount, err := query.Clone().
		Where(notificationmodel.IsReadEQ(false)).
		Count(ctx)
	if err != nil {
		return nil, 0, 0, fmt.Errorf("count unread user notifications: %w", err)
	}
	items, err := query.
		Order(ent.Desc(notificationmodel.FieldCreatedAt), ent.Desc(notificationmodel.FieldID)).
		Offset(offset).
		Limit(limit).
		All(ctx)
	if err != nil {
		return nil, 0, 0, fmt.Errorf("list user notifications: %w", err)
	}
	return items, total, unreadCount, nil
}

func (r *Repository) MarkRead(
	ctx context.Context,
	tenantID, userID, notificationID uuid.UUID,
) (*ent.Notification, error) {
	if err := r.requireActiveTenant(ctx, tenantID); err != nil {
		return nil, err
	}
	item, err := r.client.Notification.UpdateOneID(notificationID).
		Where(r.userNotificationPredicates(tenantID, userID)...).
		SetIsRead(true).
		Save(ctx)
	if ent.IsNotFound(err) {
		return nil, auth.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("mark user notification as read: %w", err)
	}
	return item, nil
}

func (r *Repository) MarkAllRead(ctx context.Context, tenantID, userID uuid.UUID) (int, error) {
	if err := r.requireActiveTenant(ctx, tenantID); err != nil {
		return 0, err
	}
	predicates := append(r.userNotificationPredicates(tenantID, userID), notificationmodel.IsReadEQ(false))
	updated, err := r.client.Notification.Update().
		Where(predicates...).
		SetIsRead(true).
		Save(ctx)
	if err != nil {
		return 0, fmt.Errorf("mark user notifications as read: %w", err)
	}
	return updated, nil
}

func (r *Repository) requireActiveTenant(ctx context.Context, tenantID uuid.UUID) error {
	if _, err := r.client.Tenant.Query().
		Where(tenant.IDEQ(tenantID), tenant.StatusEQ(tenant.StatusACTIVE)).
		Only(ctx); ent.IsNotFound(err) {
		return auth.ErrNotFound
	} else if err != nil {
		return fmt.Errorf("verify active organization for notifications: %w", err)
	}
	return nil
}

func (r *Repository) userNotifications(tenantID, userID uuid.UUID) *ent.NotificationQuery {
	return r.client.Notification.Query().Where(r.userNotificationPredicates(tenantID, userID)...)
}

func (r *Repository) userNotificationPredicates(tenantID, userID uuid.UUID) []predicate.Notification {
	return []predicate.Notification{
		notificationmodel.TenantIDEQ(tenantID),
		notificationmodel.HasRecipientWith(r.activeRecipient(tenantID, userID)...),
	}
}

func (r *Repository) activeRecipient(tenantID, userID uuid.UUID) []predicate.Membership {
	return []predicate.Membership{
		membership.TenantIDEQ(tenantID),
		membership.UserIDEQ(userID),
		membership.StatusEQ(membership.StatusACTIVE),
		membership.HasUserWith(user.IsActiveEQ(true)),
	}
}
