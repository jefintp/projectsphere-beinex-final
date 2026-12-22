package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"entgo.io/ent/dialect/sql/sqlgraph"
	"projectsphere/backend/ent"
	auditlogmodel "projectsphere/backend/ent/auditlog"
	"projectsphere/backend/ent/authsession"
	"projectsphere/backend/ent/membership"
	"projectsphere/backend/ent/tenant"
	"projectsphere/backend/ent/user"
	auditrepo "projectsphere/backend/internal/audit"
	"projectsphere/backend/internal/auth"
	"projectsphere/backend/internal/auth/dto"

	"github.com/google/uuid"
)

type Repository struct {
	client *ent.Client
}

type Account struct {
	User        *ent.User
	Memberships []*ent.Membership
}

type Registration struct {
	UserID      uuid.UUID
	TenantID    uuid.UUID
	UserName    string
	Email       string
	TenantName  string
	InitialRole string
}

func New(client *ent.Client) *Repository {
	return &Repository{client: client}
}

func (r *Repository) Register(
	ctx context.Context,
	organizationName string,
	slug string,
	contactName string,
	contactEmail string,
	contactPhone string,
	adminName string,
	email string,
	passwordHash string,
) (result Registration, err error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return Registration{}, fmt.Errorf("begin registration transaction: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			rollbackErr := tx.Rollback()
			if rollbackErr != nil {
				err = errors.Join(err, fmt.Errorf("rollback registration transaction: %w", rollbackErr))
			}
		}
	}()

	exists, err := tx.User.Query().Where(user.EmailEQ(email)).Exist(ctx)
	if err != nil {
		return Registration{}, fmt.Errorf("check registration email: %w", err)
	}
	if exists {
		return Registration{}, auth.ErrConflict
	}
	exists, err = tx.Tenant.Query().Where(tenant.SlugEQ(slug)).Exist(ctx)
	if err != nil {
		return Registration{}, fmt.Errorf("check organization slug: %w", err)
	}
	if exists {
		return Registration{}, auth.ErrConflict
	}

	org, err := tx.Tenant.Create().
		SetSlug(slug).
		SetName(organizationName).
		SetContactName(contactName).
		SetContactEmail(contactEmail).
		SetContactPhone(contactPhone).
		Save(ctx)
	if err != nil {
		return Registration{}, registrationError(err)
	}
	admin, err := tx.User.Create().
		SetName(adminName).
		SetEmail(email).
		SetPasswordHash(passwordHash).
		Save(ctx)
	if err != nil {
		return Registration{}, registrationError(err)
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
			SetTenant(org).
			SetCode(tenantRole.code).
			SetName(tenantRole.name).
			SetIsSystem(true).
			Save(ctx)
		if createErr != nil {
			return Registration{}, registrationError(createErr)
		}
		if tenantRole.code == auth.RoleOrganizationAdmin {
			adminRole = createdRole
		}
	}
	if adminRole == nil {
		return Registration{}, errors.New("initial organization role was not created")
	}
	adminMembership, err := tx.Membership.Create().
		SetTenant(org).
		SetUser(admin).
		SetRole(adminRole).
		Save(ctx)
	if err != nil {
		return Registration{}, registrationError(err)
	}
	if err := auditrepo.RecordTenantEventTx(
		ctx,
		tx,
		org.ID,
		adminMembership.ID,
		"organization_created",
		auditlogmodel.EntityTypeTENANT,
		org.ID,
	); err != nil {
		return Registration{}, err
	}

	result = Registration{
		UserID:      admin.ID,
		TenantID:    org.ID,
		UserName:    admin.Name,
		Email:       admin.Email,
		TenantName:  org.Name,
		InitialRole: adminRole.Code,
	}
	if err := tx.Commit(); err != nil {
		return Registration{}, fmt.Errorf("commit registration transaction: %w", err)
	}
	committed = true
	return result, nil
}

func (r *Repository) FindAccountByEmail(ctx context.Context, email string) (*Account, error) {
	found, err := r.client.User.Query().
		Where(user.EmailEQ(email)).
		WithMemberships(func(query *ent.MembershipQuery) {
			query.WithRole().WithTenant()
		}).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find account by email: %w", err)
	}
	return &Account{User: found, Memberships: found.Edges.Memberships}, nil
}

func (r *Repository) CreateSession(ctx context.Context, sessionID, userID uuid.UUID, expiresAt time.Time) error {
	if _, err := r.client.AuthSession.Create().
		SetID(sessionID).
		SetUserID(userID).
		SetExpiresAt(expiresAt).
		Save(ctx); err != nil {
		return fmt.Errorf("create authentication session: %w", err)
	}
	return nil
}

func (r *Repository) PasswordHash(ctx context.Context, userID uuid.UUID) (string, error) {
	account, err := r.client.User.Query().
		Where(user.IDEQ(userID), user.IsActiveEQ(true)).
		Only(ctx)
	if ent.IsNotFound(err) {
		return "", auth.ErrUnauthorized
	}
	if err != nil {
		return "", fmt.Errorf("load authenticated user's password hash: %w", err)
	}
	return account.PasswordHash, nil
}

func (r *Repository) ChangePassword(
	ctx context.Context,
	principal dto.Principal,
	currentHash string,
	newHash string,
	at time.Time,
) (err error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return fmt.Errorf("begin password change: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			rollbackErr := tx.Rollback()
			if rollbackErr != nil {
				err = errors.Join(err, fmt.Errorf("rollback password change: %w", rollbackErr))
			}
		}
	}()

	updated, err := tx.User.Update().
		Where(user.IDEQ(principal.UserID), user.IsActiveEQ(true), user.PasswordHashEQ(currentHash)).
		SetPasswordHash(newHash).
		Save(ctx)
	if err != nil {
		return fmt.Errorf("update account password: %w", err)
	}
	if updated != 1 {
		return auth.ErrCurrentPassword
	}
	if _, err := tx.AuthSession.Update().
		Where(
			authsession.UserIDEQ(principal.UserID),
			authsession.IDNEQ(principal.SessionID),
			authsession.RevokedAtIsNil(),
		).
		SetRevokedAt(at).
		Save(ctx); err != nil {
		return fmt.Errorf("revoke other sessions after password change: %w", err)
	}
	if principal.TenantID != nil {
		if err := auditrepo.RecordTenantEventTxForUser(
			ctx,
			tx,
			*principal.TenantID,
			principal.UserID,
			"account_password_changed",
			auditlogmodel.EntityTypeUSER,
			principal.UserID,
		); err != nil {
			return err
		}
	} else if err := auditrepo.RecordPlatformEvent(
		ctx,
		tx,
		principal.UserID,
		"account_password_changed",
		auditlogmodel.EntityTypeUSER,
		principal.UserID,
	); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit password change: %w", err)
	}
	committed = true
	return nil
}

func (r *Repository) ResolveSession(ctx context.Context, claims dto.TokenClaims) (dto.Principal, error) {
	sessionID, err := uuid.Parse(claims.SessionID)
	if err != nil {
		return dto.Principal{}, auth.ErrInvalidToken
	}
	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return dto.Principal{}, auth.ErrInvalidToken
	}

	session, err := r.client.AuthSession.Query().
		Where(
			authsession.IDEQ(sessionID),
			authsession.UserIDEQ(userID),
			authsession.ExpiresAtGT(time.Now()),
			authsession.RevokedAtIsNil(),
		).
		WithUser().
		Only(ctx)
	if ent.IsNotFound(err) {
		return dto.Principal{}, auth.ErrInvalidToken
	}
	if err != nil {
		return dto.Principal{}, fmt.Errorf("load authentication session: %w", err)
	}
	account := session.Edges.User
	if account == nil || !account.IsActive {
		return dto.Principal{}, auth.ErrInvalidToken
	}
	if account.PlatformRole != nil {
		return principalForSession(account, session.ID, claims, nil)
	}
	if claims.TenantID == nil {
		return dto.Principal{}, auth.ErrInvalidToken
	}
	membershipRecord, err := r.client.Membership.Query().
		Where(
			membership.UserIDEQ(account.ID),
			membership.TenantIDEQ(*claims.TenantID),
		).
		WithRole().
		WithTenant().
		Only(ctx)
	if ent.IsNotFound(err) {
		return dto.Principal{}, auth.ErrInvalidToken
	}
	if err != nil {
		return dto.Principal{}, fmt.Errorf("resolve user organization membership: %w", err)
	}
	return principalForSession(account, session.ID, claims, membershipRecord)
}

func principalForSession(
	account *ent.User,
	sessionID uuid.UUID,
	claims dto.TokenClaims,
	member *ent.Membership,
) (dto.Principal, error) {
	if account == nil || !account.IsActive {
		return dto.Principal{}, auth.ErrInvalidToken
	}
	principal := dto.Principal{
		UserID:    account.ID,
		SessionID: sessionID,
		Name:      account.Name,
		Email:     account.Email,
	}
	if account.PlatformRole != nil {
		if *account.PlatformRole != user.PlatformRoleSUPER_ADMIN ||
			claims.Role != auth.RoleSuperAdmin ||
			claims.TenantID != nil ||
			member != nil {
			return dto.Principal{}, auth.ErrInvalidToken
		}
		principal.Role = auth.RoleSuperAdmin
		return principal, nil
	}
	if claims.TenantID == nil ||
		member == nil ||
		member.UserID != account.ID ||
		member.TenantID != *claims.TenantID ||
		member.Status != membership.StatusACTIVE ||
		member.Edges.Tenant == nil ||
		member.Edges.Tenant.Status != tenant.StatusACTIVE ||
		member.Edges.Role == nil ||
		!auth.IsTenantRole(member.Edges.Role.Code) ||
		member.Edges.Role.Code != claims.Role {
		return dto.Principal{}, auth.ErrInvalidToken
	}
	tenantID := member.TenantID
	principal.Role = member.Edges.Role.Code
	principal.TenantID = &tenantID
	principal.TenantName = member.Edges.Tenant.Name
	return principal, nil
}

func (r *Repository) RevokeSession(ctx context.Context, principal dto.Principal, at time.Time) error {
	updated, err := r.client.AuthSession.Update().
		Where(
			authsession.IDEQ(principal.SessionID),
			authsession.UserIDEQ(principal.UserID),
			authsession.RevokedAtIsNil(),
		).
		SetRevokedAt(at).
		Save(ctx)
	if err != nil {
		return fmt.Errorf("revoke authentication session: %w", err)
	}
	if updated != 1 {
		return auth.ErrInvalidToken
	}
	return nil
}

func registrationError(err error) error {
	if sqlgraph.IsConstraintError(err) {
		return auth.ErrConflict
	}
	return fmt.Errorf("create registration records: %w", err)
}
