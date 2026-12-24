package audit

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"projectsphere/backend/ent"
	auditlogmodel "projectsphere/backend/ent/auditlog"
	"projectsphere/backend/ent/membership"
)

type contextKey string

const actorUserContextKey contextKey = "audit.actor_user_id"

func WithActor(ctx context.Context, actorUserID uuid.UUID) context.Context {
	return context.WithValue(ctx, actorUserContextKey, actorUserID)
}

func ActorUserID(ctx context.Context) (uuid.UUID, bool) {
	actorUserID, ok := ctx.Value(actorUserContextKey).(uuid.UUID)
	return actorUserID, ok
}

type Repository struct {
	client *ent.Client
}

func New(client *ent.Client) *Repository {
	return &Repository{client: client}
}

func RecordTenantEvent(
	ctx context.Context,
	client *ent.Client,
	tenantID, actorUserID uuid.UUID,
	action string,
	entityType auditlogmodel.EntityType,
	entityID uuid.UUID,
) error {
	member, err := client.Membership.Query().
		Where(membership.TenantIDEQ(tenantID), membership.UserIDEQ(actorUserID)).
		Only(ctx)
	if ent.IsNotFound(err) {
		return fmt.Errorf("find tenant audit actor")
	}
	if err != nil {
		return fmt.Errorf("find tenant audit actor: %w", err)
	}
	if _, err := client.AuditLog.Create().
		SetTenantID(tenantID).
		SetActorMembershipID(member.ID).
		SetAction(action).
		SetEntityType(entityType).
		SetEntityID(entityID).
		Save(ctx); err != nil {
		return fmt.Errorf("create tenant audit log: %w", err)
	}
	return nil
}

func RecordTenantEventTx(
	ctx context.Context,
	tx *ent.Tx,
	tenantID, actorMembershipID uuid.UUID,
	action string,
	entityType auditlogmodel.EntityType,
	entityID uuid.UUID,
) error {
	if _, err := tx.AuditLog.Create().
		SetTenantID(tenantID).
		SetActorMembershipID(actorMembershipID).
		SetAction(action).
		SetEntityType(entityType).
		SetEntityID(entityID).
		Save(ctx); err != nil {
		return fmt.Errorf("create tenant audit log: %w", err)
	}
	return nil
}

func RecordTenantEventTxForUser(
	ctx context.Context,
	tx *ent.Tx,
	tenantID, actorUserID uuid.UUID,
	action string,
	entityType auditlogmodel.EntityType,
	entityID uuid.UUID,
) error {
	member, err := tx.Membership.Query().
		Where(membership.TenantIDEQ(tenantID), membership.UserIDEQ(actorUserID)).
		Only(ctx)
	if ent.IsNotFound(err) {
		return fmt.Errorf("find tenant audit actor")
	}
	if err != nil {
		return fmt.Errorf("find tenant audit actor: %w", err)
	}
	return RecordTenantEventTx(ctx, tx, tenantID, member.ID, action, entityType, entityID)
}

func RecordPlatformEvent(
	ctx context.Context,
	tx *ent.Tx,
	actorUserID uuid.UUID,
	action string,
	entityType auditlogmodel.EntityType,
	entityID uuid.UUID,
) error {
	if _, err := tx.AuditLog.Create().
		SetActorUserID(actorUserID).
		SetAction(action).
		SetEntityType(entityType).
		SetEntityID(entityID).
		Save(ctx); err != nil {
		return fmt.Errorf("create platform audit log: %w", err)
	}
	return nil
}

func (r *Repository) ListTenant(ctx context.Context, tenantID uuid.UUID, offset, limit int) ([]*ent.AuditLog, int, error) {
	query := r.client.AuditLog.Query().
		Where(
			auditlogmodel.TenantIDEQ(tenantID),
		)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count tenant audit logs: %w", err)
	}
	items, err := query.
		WithActorMembership(func(query *ent.MembershipQuery) {
			query.WithUser()
		}).
		Order(ent.Desc(auditlogmodel.FieldCreatedAt), ent.Desc(auditlogmodel.FieldID)).
		Offset(offset).
		Limit(limit).
		All(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("list tenant audit logs: %w", err)
	}
	return items, total, nil
}

func (r *Repository) ListPlatform(ctx context.Context, offset, limit int) ([]*ent.AuditLog, int, error) {
	query := r.client.AuditLog.Query().
		Where(auditlogmodel.TenantIDIsNil())
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count platform audit logs: %w", err)
	}
	items, err := query.
		Order(ent.Desc(auditlogmodel.FieldCreatedAt), ent.Desc(auditlogmodel.FieldID)).
		Offset(offset).
		Limit(limit).
		All(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("list platform audit logs: %w", err)
	}
	return items, total, nil
}
