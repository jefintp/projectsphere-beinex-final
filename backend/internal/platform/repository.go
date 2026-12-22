package platform

import (
	"context"
	"errors"
	"fmt"

	"entgo.io/ent/dialect/sql/sqlgraph"
	"github.com/google/uuid"
	"projectsphere/backend/ent"
	auditlogmodel "projectsphere/backend/ent/auditlog"
	tenantmodel "projectsphere/backend/ent/tenant"
	"projectsphere/backend/ent/user"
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

func (r *Repository) CreateOrganization(
	ctx context.Context,
	actorUserID uuid.UUID,
	name string,
	slug string,
	contactName string,
	contactEmail string,
	contactPhone string,
	adminName string,
	adminEmail string,
	adminPasswordHash string,
) (result *ent.Tenant, err error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin platform organization creation: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				err = errors.Join(err, fmt.Errorf("rollback platform organization creation: %w", rollbackErr))
			}
		}
	}()

	exists, err := tx.User.Query().Where(user.EmailEQ(adminEmail)).Exist(ctx)
	if err != nil {
		return nil, fmt.Errorf("check initial administrator email: %w", err)
	}
	if exists {
		return nil, auth.ErrConflict
	}
	tenantRecord, err := tx.Tenant.Create().
		SetName(name).
		SetSlug(slug).
		SetContactName(contactName).
		SetContactEmail(contactEmail).
		SetContactPhone(contactPhone).
		Save(ctx)
	if err != nil {
		if sqlgraph.IsConstraintError(err) {
			return nil, auth.ErrConflict
		}
		return nil, fmt.Errorf("create platform organization: %w", err)
	}

	var adminRole *ent.Role
	for _, tenantRole := range []struct {
		code string
		name string
	}{
		{code: auth.RoleOrganizationAdmin, name: "Organization Admin"},
		{code: auth.RoleProjectManager, name: "Project Manager"},
		{code: auth.RoleTeamMember, name: "Team Member"},
	} {
		createdRole, createErr := tx.Role.Create().
			SetTenant(tenantRecord).
			SetCode(tenantRole.code).
			SetName(tenantRole.name).
			SetIsSystem(true).
			Save(ctx)
		if createErr != nil {
			return nil, fmt.Errorf("create initial organization roles: %w", createErr)
		}
		if tenantRole.code == auth.RoleOrganizationAdmin {
			adminRole = createdRole
		}
	}
	if adminRole == nil {
		return nil, errors.New("initial organization role was not created")
	}
	admin, err := tx.User.Create().
		SetName(adminName).
		SetEmail(adminEmail).
		SetPasswordHash(adminPasswordHash).
		Save(ctx)
	if err != nil {
		if sqlgraph.IsConstraintError(err) {
			return nil, auth.ErrConflict
		}
		return nil, fmt.Errorf("create initial organization administrator: %w", err)
	}
	if _, err := tx.Membership.Create().
		SetTenant(tenantRecord).
		SetUser(admin).
		SetRole(adminRole).
		Save(ctx); err != nil {
		return nil, fmt.Errorf("create initial organization administrator membership: %w", err)
	}
	if err := auditrepo.RecordPlatformEvent(
		ctx,
		tx,
		actorUserID,
		"organization_created",
		auditlogmodel.EntityTypeTENANT,
		tenantRecord.ID,
	); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit platform organization creation: %w", err)
	}
	committed = true
	return tenantRecord, nil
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
