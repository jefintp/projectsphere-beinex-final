package platform

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"projectsphere/backend/ent"
	tenantmodel "projectsphere/backend/ent/tenant"
	"projectsphere/backend/internal/auth"
	authdto "projectsphere/backend/internal/auth/dto"
)

type RepositoryInterface interface {
	List(context.Context) ([]*ent.Tenant, error)
	Get(context.Context, uuid.UUID) (*ent.Tenant, error)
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

var _ = fmt.Sprintf
