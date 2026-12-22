package platform

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"projectsphere/backend/ent"
	tenantmodel "projectsphere/backend/ent/tenant"
	"projectsphere/backend/internal/auth"
	authdto "projectsphere/backend/internal/auth/dto"
	"projectsphere/backend/internal/organization"
)

type RepositoryInterface interface {
	List(context.Context) ([]*ent.Tenant, error)
	Get(context.Context, uuid.UUID) (*ent.Tenant, error)
	CreateOrganization(
		context.Context,
		uuid.UUID,
		string,
		string,
		string,
		string,
		string,
		string,
		string,
		string,
	) (*ent.Tenant, error)
	SetStatus(context.Context, uuid.UUID, uuid.UUID, string) (*ent.Tenant, error)
}

type PlatformService struct {
	repository RepositoryInterface
}

func NewService(repository RepositoryInterface) *PlatformService {
	return &PlatformService{repository: repository}
}

func (s *PlatformService) List(ctx context.Context) ([]*ent.Tenant, error) {
	return s.repository.List(ctx)
}

func (s *PlatformService) Get(ctx context.Context, tenantID uuid.UUID) (*ent.Tenant, error) {
	return s.repository.Get(ctx, tenantID)
}

func (s *PlatformService) CreateOrganization(
	ctx context.Context,
	principal authdto.Principal,
	request CreateOrganizationRequest,
) (*ent.Tenant, error) {
	if principal.Role != auth.RoleSuperAdmin || principal.UserID == uuid.Nil {
		return nil, auth.ErrForbidden
	}
	if err := request.Validate(); err != nil {
		return nil, auth.ErrInvalidRequest
	}
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(request.AdminPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, auth.Internal(err)
	}
	item, err := s.repository.CreateOrganization(
		ctx,
		principal.UserID,
		strings.TrimSpace(request.Name),
		organization.Slug(request.Name),
		strings.TrimSpace(request.ContactName),
		authdto.NormalizeEmail(request.ContactEmail),
		strings.TrimSpace(request.ContactPhone),
		strings.TrimSpace(request.AdminName),
		authdto.NormalizeEmail(request.AdminEmail),
		string(passwordHash),
	)
	if err != nil {
		var publicError *auth.Error
		if errors.As(err, &publicError) {
			return nil, err
		}
		return nil, auth.Internal(fmt.Errorf("create organization: %w", err))
	}
	return item, nil
}

func (s *PlatformService) SetStatus(
	ctx context.Context,
	principal authdto.Principal,
	tenantID uuid.UUID,
	request UpdateStatusRequest,
) (*ent.Tenant, error) {
	if principal.Role != auth.RoleSuperAdmin || principal.UserID == uuid.Nil {
		return nil, auth.ErrForbidden
	}
	if request.Status != string(tenantmodel.StatusACTIVE) && request.Status != string(tenantmodel.StatusINACTIVE) {
		return nil, auth.ErrInvalidRequest
	}
	return s.repository.SetStatus(ctx, principal.UserID, tenantID, request.Status)
}
