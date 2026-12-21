package platform

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"projectsphere/backend/ent"
	auditlogmodel "projectsphere/backend/ent/auditlog"
	tenantmodel "projectsphere/backend/ent/tenant"
	auditrepo "projectsphere/backend/internal/audit"
	"projectsphere/backend/internal/auth"
)

type Repository struct {
	client *ent.Client
}

func NewRepository(client *ent.Client) *Repository {
	return &Repository{client: client}
}

func (r *Repository) List(ctx context.Context) ([]*ent.Tenant, error) {
	items, err := r.client.Tenant.Query().
		Order(ent.Asc(tenantmodel.FieldName), ent.Asc(tenantmodel.FieldID)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("list organizations: %w", err)
	}
	return items, nil
}

func (r *Repository) Get(ctx context.Context, tenantID uuid.UUID) (*ent.Tenant, error) {
	item, err := r.client.Tenant.Get(ctx, tenantID)
	if ent.IsNotFound(err) {
		return nil, auth.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get organization: %w", err)
	}
	return item, nil
}

func (r *Repository) SetStatus(
	ctx context.Context,
	actorUserID, tenantID uuid.UUID,
	status string,
) (*ent.Tenant, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin organization status update: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()
	item, err := tx.Tenant.UpdateOneID(tenantID).
		SetStatus(tenantmodel.Status(status)).
		Save(ctx)
	if ent.IsNotFound(err) {
		return nil, auth.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update organization status: %w", err)
	}
	action := "organization_activated"
	if status == string(tenantmodel.StatusINACTIVE) {
		action = "organization_deactivated"
	}
	if err := auditrepo.RecordPlatformEvent(
		ctx,
		tx,
		actorUserID,
		action,
		auditlogmodel.EntityTypeTENANT,
		tenantID,
	); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit organization status update: %w", err)
	}
	committed = true
	return item, nil
}
