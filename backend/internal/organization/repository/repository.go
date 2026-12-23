package repository

import (
	"context"
	"errors"
	"fmt"

	"entgo.io/ent/dialect/sql/sqlgraph"
	"projectsphere/backend/ent"
	auditlogmodel "projectsphere/backend/ent/auditlog"
	"projectsphere/backend/ent/membership"
	"projectsphere/backend/ent/role"
	"projectsphere/backend/ent/tenant"
	"projectsphere/backend/ent/user"
	auditrepo "projectsphere/backend/internal/audit"
	"projectsphere/backend/internal/auth"

	"github.com/google/uuid"
)

type Repository struct {
	client *ent.Client
}

type ManagedUser struct {
	User       *ent.User
	Membership *ent.Membership
	RoleCode   string
}

func New(client *ent.Client) *Repository {
	return &Repository{client: client}
}

func (r *Repository) GetOrganization(ctx context.Context, tenantID uuid.UUID) (*ent.Tenant, error) {
	organization, err := r.client.Tenant.Query().
		Where(tenant.IDEQ(tenantID), tenant.StatusEQ(tenant.StatusACTIVE)).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, auth.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get tenant organization: %w", err)
	}
	return organization, nil
}

func (r *Repository) UpdateOrganization(
	ctx context.Context,
	tenantID uuid.UUID,
	name string,
	contactName string,
	contactEmail string,
	contactPhone string,
) (result *ent.Tenant, err error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin organization profile update: %w", err)
	}
	committed := false
	defer rollbackUnlessCommitted(tx, &committed, &err, "organization profile update")()

	updated, err := tx.Tenant.Update().
		Where(tenant.IDEQ(tenantID), tenant.StatusEQ(tenant.StatusACTIVE)).
		SetName(name).
		SetContactName(contactName).
		SetContactEmail(contactEmail).
		SetContactPhone(contactPhone).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("update tenant organization: %w", err)
	}
	if updated != 1 {
		return nil, auth.ErrNotFound
	}
	if actorUserID, ok := auditrepo.ActorUserID(ctx); ok {
		if err := auditrepo.RecordTenantEventTxForUser(
			ctx, tx, tenantID, actorUserID, "organization_updated",
			auditlogmodel.EntityTypeTENANT, tenantID,
		); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit organization profile update: %w", err)
	}
	committed = true
	return r.GetOrganization(ctx, tenantID)
}

func (r *Repository) ListUsers(
	ctx context.Context,
	tenantID uuid.UUID,
	offset int,
	limit int,
	roleCode string,
) ([]*ManagedUser, int, error) {
	_, err := r.client.Tenant.Query().
		Where(tenant.IDEQ(tenantID), tenant.StatusEQ(tenant.StatusACTIVE)).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, 0, auth.ErrNotFound
	}
	if err != nil {
		return nil, 0, fmt.Errorf("verify active organization for user listing: %w", err)
	}
	base := r.client.Membership.Query().Where(membership.TenantIDEQ(tenantID))
	if roleCode != "" {
		base = base.Where(
			membership.StatusEQ(membership.StatusACTIVE),
			membership.HasRoleWith(
				role.TenantIDEQ(tenantID),
				role.CodeEQ(roleCode),
			),
			membership.HasUserWith(user.IsActiveEQ(true)),
		)
	}
	total, err := base.Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count organization memberships: %w", err)
	}
	memberships, err := base.
		WithUser().
		WithRole().
		Order(ent.Asc(membership.FieldCreatedAt), ent.Asc(membership.FieldID)).
		Offset(offset).
		Limit(limit).
		All(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("list organization memberships: %w", err)
	}
	users := make([]*ManagedUser, 0, len(memberships))
	for _, item := range memberships {
		managedUser, err := managedUserFromMembership(item)
		if err != nil {
			return nil, 0, err
		}
		users = append(users, managedUser)
	}
	return users, total, nil
}

func (r *Repository) CreateUser(
	ctx context.Context,
	tenantID uuid.UUID,
	name string,
	email string,
	passwordHash string,
	roleCode string,
) (result *ManagedUser, err error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin organization user creation: %w", err)
	}
	committed := false
	defer rollbackUnlessCommitted(tx, &committed, &err, "organization user creation")()

	activeTenant, err := tx.Tenant.Query().
		Where(tenant.IDEQ(tenantID), tenant.StatusEQ(tenant.StatusACTIVE)).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, auth.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("verify organization for user creation: %w", err)
	}
	exists, err := tx.User.Query().Where(user.EmailEQ(email)).Exist(ctx)
	if err != nil {
		return nil, fmt.Errorf("check organization user email: %w", err)
	}
	if exists {
		return nil, auth.ErrConflict
	}
	organizationRole, err := tx.Role.Query().
		Where(role.TenantIDEQ(tenantID), role.CodeEQ(roleCode)).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, auth.ErrInvalidRole
	}
	if err != nil {
		return nil, fmt.Errorf("find organization role: %w", err)
	}
	createdUser, err := tx.User.Create().
		SetName(name).
		SetEmail(email).
		SetPasswordHash(passwordHash).
		Save(ctx)
	if err != nil {
		return nil, organizationWriteError(err)
	}
	createdMembership, err := tx.Membership.Create().
		SetTenant(activeTenant).
		SetUser(createdUser).
		SetRole(organizationRole).
		Save(ctx)
	if err != nil {
		return nil, organizationWriteError(err)
	}
	result = &ManagedUser{User: createdUser, Membership: createdMembership, RoleCode: organizationRole.Code}
	if actorUserID, ok := auditrepo.ActorUserID(ctx); ok {
		if err := auditrepo.RecordTenantEventTxForUser(
			ctx, tx, tenantID, actorUserID, "user_created",
			auditlogmodel.EntityTypeUSER, createdUser.ID,
		); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit organization user creation: %w", err)
	}
	committed = true
	return result, nil
}

func (r *Repository) UpdateUser(
	ctx context.Context,
	tenantID uuid.UUID,
	userID uuid.UUID,
	name string,
	email string,
) (result *ManagedUser, err error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin organization user update: %w", err)
	}
	committed := false
	defer rollbackUnlessCommitted(tx, &committed, &err, "organization user update")()

	if err := requireActiveTenant(ctx, tx, tenantID); err != nil {
		return nil, err
	}
	member, err := tx.Membership.Query().
		Where(membership.TenantIDEQ(tenantID), membership.UserIDEQ(userID)).
		WithUser().
		WithRole().
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, auth.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find organization membership for update: %w", err)
	}
	shared, err := tx.Membership.Query().
		Where(membership.UserIDEQ(userID), membership.TenantIDNEQ(tenantID)).
		Exist(ctx)
	if err != nil {
		return nil, fmt.Errorf("check shared account memberships: %w", err)
	}
	if shared {
		return nil, auth.ErrSharedProfile
	}
	emailExists, err := tx.User.Query().
		Where(user.EmailEQ(email), user.IDNEQ(userID)).
		Exist(ctx)
	if err != nil {
		return nil, fmt.Errorf("check updated organization user email: %w", err)
	}
	if emailExists {
		return nil, auth.ErrConflict
	}
	updatedUser, err := tx.User.UpdateOneID(userID).
		SetName(name).
		SetEmail(email).
		Save(ctx)
	if err != nil {
		return nil, organizationWriteError(err)
	}
	member.Edges.User = updatedUser
	result, err = managedUserFromMembership(member)
	if err != nil {
		return nil, err
	}
	if actorUserID, ok := auditrepo.ActorUserID(ctx); ok {
		if err := auditrepo.RecordTenantEventTxForUser(
			ctx, tx, tenantID, actorUserID, "user_updated",
			auditlogmodel.EntityTypeUSER, userID,
		); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit organization user update: %w", err)
	}
	committed = true
	return result, nil
}

func (r *Repository) ChangeUserRole(
	ctx context.Context,
	tenantID uuid.UUID,
	userID uuid.UUID,
	roleCode string,
) (result *ManagedUser, err error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin organization role change: %w", err)
	}
	committed := false
	defer rollbackUnlessCommitted(tx, &committed, &err, "organization role change")()

	if err := requireActiveTenant(ctx, tx, tenantID); err != nil {
		return nil, err
	}
	member, err := tx.Membership.Query().
		Where(membership.TenantIDEQ(tenantID), membership.UserIDEQ(userID)).
		WithUser().
		WithRole().
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, auth.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find organization membership for role change: %w", err)
	}
	targetRole, err := tx.Role.Query().
		Where(role.TenantIDEQ(tenantID), role.CodeEQ(roleCode)).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, auth.ErrInvalidRole
	}
	if err != nil {
		return nil, fmt.Errorf("find tenant-scoped target role: %w", err)
	}
	updatedMembership, err := tx.Membership.UpdateOneID(member.ID).
		Where(membership.TenantIDEQ(tenantID)).
		SetRole(targetRole).
		Save(ctx)
	if err != nil {
		return nil, organizationWriteError(err)
	}
	updatedMembership.Edges.User = member.Edges.User
	updatedMembership.Edges.Role = targetRole
	result, err = managedUserFromMembership(updatedMembership)
	if err != nil {
		return nil, err
	}
	if actorUserID, ok := auditrepo.ActorUserID(ctx); ok {
		if err := auditrepo.RecordTenantEventTxForUser(
			ctx, tx, tenantID, actorUserID, "user_role_changed",
			auditlogmodel.EntityTypeUSER, userID,
		); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit organization role change: %w", err)
	}
	committed = true
	return result, nil
}

func (r *Repository) DeactivateUser(
	ctx context.Context,
	tenantID uuid.UUID,
	userID uuid.UUID,
) (result *ManagedUser, err error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin organization user deactivation: %w", err)
	}
	committed := false
	defer rollbackUnlessCommitted(tx, &committed, &err, "organization user deactivation")()

	if err := requireActiveTenant(ctx, tx, tenantID); err != nil {
		return nil, err
	}
	member, err := tx.Membership.Query().
		Where(membership.TenantIDEQ(tenantID), membership.UserIDEQ(userID)).
		WithUser().
		WithRole().
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, auth.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find organization membership for deactivation: %w", err)
	}
	updatedMembership, err := tx.Membership.UpdateOneID(member.ID).
		Where(membership.TenantIDEQ(tenantID)).
		SetStatus(membership.StatusINACTIVE).
		Save(ctx)
	if err != nil {
		return nil, organizationWriteError(err)
	}
	updatedMembership.Edges.User = member.Edges.User
	updatedMembership.Edges.Role = member.Edges.Role
	result, err = managedUserFromMembership(updatedMembership)
	if err != nil {
		return nil, err
	}
	if actorUserID, ok := auditrepo.ActorUserID(ctx); ok {
		if err := auditrepo.RecordTenantEventTxForUser(
			ctx, tx, tenantID, actorUserID, "user_deactivated",
			auditlogmodel.EntityTypeUSER, userID,
		); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit organization user deactivation: %w", err)
	}
	committed = true
	return result, nil
}

func (r *Repository) ActivateUser(
	ctx context.Context,
	tenantID uuid.UUID,
	userID uuid.UUID,
) (result *ManagedUser, err error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin organization user activation: %w", err)
	}
	committed := false
	defer rollbackUnlessCommitted(tx, &committed, &err, "organization user activation")()

	if err := requireActiveTenant(ctx, tx, tenantID); err != nil {
		return nil, err
	}
	member, err := tx.Membership.Query().
		Where(membership.TenantIDEQ(tenantID), membership.UserIDEQ(userID)).
		WithUser().
		WithRole().
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, auth.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find organization membership for activation: %w", err)
	}
	updatedMembership, err := tx.Membership.UpdateOneID(member.ID).
		Where(membership.TenantIDEQ(tenantID)).
		SetStatus(membership.StatusACTIVE).
		Save(ctx)
	if err != nil {
		return nil, organizationWriteError(err)
	}
	updatedMembership.Edges.User = member.Edges.User
	updatedMembership.Edges.Role = member.Edges.Role
	result, err = managedUserFromMembership(updatedMembership)
	if err != nil {
		return nil, err
	}
	if actorUserID, ok := auditrepo.ActorUserID(ctx); ok {
		if err := auditrepo.RecordTenantEventTxForUser(
			ctx, tx, tenantID, actorUserID, "user_activated",
			auditlogmodel.EntityTypeUSER, userID,
		); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit organization user activation: %w", err)
	}
	committed = true
	return result, nil
}

func managedUserFromMembership(member *ent.Membership) (*ManagedUser, error) {
	if member.Edges.User == nil || member.Edges.Role == nil {
		return nil, errors.New("organization membership is missing its user or role relation")
	}
	return &ManagedUser{
		User:       member.Edges.User,
		Membership: member,
		RoleCode:   member.Edges.Role.Code,
	}, nil
}

func organizationWriteError(err error) error {
	if sqlgraph.IsConstraintError(err) {
		return auth.ErrConflict
	}
	return fmt.Errorf("write organization management record: %w", err)
}

func rollbackUnlessCommitted(tx *ent.Tx, committed *bool, resultErr *error, operation string) func() {
	return func() {
		if !*committed {
			if err := tx.Rollback(); err != nil {
				*resultErr = errors.Join(*resultErr, fmt.Errorf("rollback %s: %w", operation, err))
			}
		}
	}
}

func requireActiveTenant(ctx context.Context, tx *ent.Tx, tenantID uuid.UUID) error {
	if _, err := tx.Tenant.Query().
		Where(tenant.IDEQ(tenantID), tenant.StatusEQ(tenant.StatusACTIVE)).
		Only(ctx); ent.IsNotFound(err) {
		return auth.ErrNotFound
	} else if err != nil {
		return fmt.Errorf("verify active organization: %w", err)
	}
	return nil
}
