package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"projectsphere/backend/ent"
	"projectsphere/backend/ent/membership"
	"projectsphere/backend/ent/tenant"
	"projectsphere/backend/ent/user"
	"projectsphere/backend/internal/auth"
	"projectsphere/backend/internal/auth/dto"
	"projectsphere/backend/internal/auth/repository"
	"projectsphere/backend/internal/auth/token"
	"projectsphere/backend/internal/organization"
)

type Repository interface {
	Register(context.Context, string, string, string, string, string, string, string, string) (repository.Registration, error)
	FindAccountByEmail(context.Context, string) (*repository.Account, error)
	PasswordHash(context.Context, uuid.UUID) (string, error)
	ChangePassword(context.Context, dto.Principal, string, string, time.Time) error
	CreateSession(context.Context, uuid.UUID, uuid.UUID, time.Time) error
	ResolveSession(context.Context, dto.TokenClaims) (dto.Principal, error)
	RevokeSession(context.Context, dto.Principal, time.Time) error
}

type Service struct {
	repository Repository
	tokens     *token.Manager
	now        func() time.Time
}

func New(repository Repository, tokens *token.Manager) *Service {
	return &Service{
		repository: repository,
		tokens:     tokens,
		now:        time.Now,
	}
}

func (s *Service) Register(ctx context.Context, request dto.RegisterRequest) (dto.Profile, error) {
	if err := request.Validate(); err != nil {
		return dto.Profile{}, auth.ErrInvalidRequest
	}
	email := dto.NormalizeEmail(request.Email)
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		return dto.Profile{}, auth.Internal(err)
	}
	account, err := s.repository.Register(
		ctx,
		strings.TrimSpace(request.OrganizationName),
		organization.Slug(request.OrganizationName),
		strings.TrimSpace(request.ContactName),
		dto.NormalizeEmail(request.ContactEmail),
		strings.TrimSpace(request.ContactPhone),
		strings.TrimSpace(request.AdminName),
		email,
		string(passwordHash),
	)
	if err != nil {
		return dto.Profile{}, publicOrInternal(err)
	}
	tenantID := account.TenantID
	return dto.Profile{
		ID:       account.UserID,
		Name:     account.UserName,
		Email:    account.Email,
		Role:     account.InitialRole,
		TenantID: &tenantID,
		Tenant:   account.TenantName,
	}, nil
}

func (s *Service) Login(ctx context.Context, request dto.LoginRequest) (dto.AuthResponse, error) {
	if err := request.Validate(); err != nil {
		return dto.AuthResponse{}, auth.ErrInvalidRequest
	}
	account, err := s.repository.FindAccountByEmail(ctx, dto.NormalizeEmail(request.Email))
	if err != nil {
		return dto.AuthResponse{}, auth.Internal(err)
	}
	if account == nil || !account.User.IsActive ||
		bcrypt.CompareHashAndPassword([]byte(account.User.PasswordHash), []byte(request.Password)) != nil {
		return dto.AuthResponse{}, auth.ErrInvalidLogin
	}

	roleCode, tenantID, tenantName, err := activeIdentity(account)
	if err != nil {
		return dto.AuthResponse{}, err
	}
	now := s.now()
	accessToken, sessionID, expiresAt, err := s.tokens.Issue(account.User.ID, roleCode, tenantID, now)
	if err != nil {
		return dto.AuthResponse{}, auth.Internal(err)
	}
	if err := s.repository.CreateSession(ctx, sessionID, account.User.ID, expiresAt); err != nil {
		return dto.AuthResponse{}, auth.Internal(err)
	}

	profile := dto.Profile{
		ID:     account.User.ID,
		Name:   account.User.Name,
		Email:  account.User.Email,
		Role:   roleCode,
		Tenant: tenantName,
	}
	if tenantID != nil {
		profile.TenantID = tenantID
	}
	return dto.AuthResponse{
		AccessToken: accessToken,
		TokenType:   "Bearer",
		ExpiresIn:   int64(s.tokens.TTL().Seconds()),
		User:        profile,
	}, nil
}

func (s *Service) Authenticate(ctx context.Context, rawToken string) (dto.Principal, error) {
	claims, err := s.tokens.Parse(rawToken)
	if err != nil {
		return dto.Principal{}, auth.ErrInvalidToken
	}
	var tenantID *uuid.UUID
	if claims.TenantID != nil {
		tenantID = claims.TenantID
	}
	principal, err := s.repository.ResolveSession(ctx, dto.TokenClaims{
		UserID:    claims.Subject,
		SessionID: claims.ID,
		Role:      claims.Role,
		TenantID:  tenantID,
	})
	if err != nil {
		return dto.Principal{}, publicOrInternal(err)
	}
	return principal, nil
}

func (s *Service) Logout(ctx context.Context, principal dto.Principal) error {
	if err := s.repository.RevokeSession(ctx, principal, s.now()); err != nil {
		return publicOrInternal(err)
	}
	return nil
}

func (s *Service) ChangePassword(
	ctx context.Context,
	principal dto.Principal,
	request dto.ChangePasswordRequest,
) error {
	if err := request.Validate(); err != nil {
		return auth.ErrInvalidRequest
	}
	passwordHash, err := s.repository.PasswordHash(ctx, principal.UserID)
	if err != nil {
		return publicOrInternal(err)
	}
	if bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(request.CurrentPassword)) != nil {
		return auth.ErrCurrentPassword
	}
	newPasswordHash, err := bcrypt.GenerateFromPassword([]byte(request.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return auth.Internal(err)
	}
	if err := s.repository.ChangePassword(
		ctx,
		principal,
		passwordHash,
		string(newPasswordHash),
		s.now(),
	); err != nil {
		return publicOrInternal(err)
	}
	return nil
}

func Profile(principal dto.Principal) dto.Profile {
	profile := dto.Profile{
		ID:     principal.UserID,
		Name:   principal.Name,
		Email:  principal.Email,
		Role:   principal.Role,
		Tenant: principal.TenantName,
	}
	if principal.TenantID != nil {
		profile.TenantID = principal.TenantID
	}
	return profile
}

func activeIdentity(account *repository.Account) (string, *uuid.UUID, string, error) {
	if account.User.PlatformRole != nil {
		if *account.User.PlatformRole == user.PlatformRoleSUPER_ADMIN {
			return auth.RoleSuperAdmin, nil, "", nil
		}
		return "", nil, "", auth.ErrInvalidLogin
	}

	var active []*ent.Membership
	for _, item := range account.Memberships {
		if item.Status == membership.StatusACTIVE &&
			item.Edges.Tenant != nil &&
			item.Edges.Tenant.Status == tenant.StatusACTIVE &&
			item.Edges.Role != nil &&
			auth.IsTenantRole(item.Edges.Role.Code) {
			active = append(active, item)
		}
	}
	if len(active) > 1 {
		return "", nil, "", auth.ErrTenantContext
	}
	if len(active) == 0 {
		return "", nil, "", auth.ErrInvalidLogin
	}
	tenantID := active[0].TenantID
	return active[0].Edges.Role.Code, &tenantID, active[0].Edges.Tenant.Name, nil
}

func publicOrInternal(err error) error {
	var authError *auth.Error
	if errors.As(err, &authError) {
		return err
	}
	return auth.Internal(err)
}
