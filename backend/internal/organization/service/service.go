package service

import (
	"context"
	"errors"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"projectsphere/backend/ent"
	auditrepo "projectsphere/backend/internal/audit"
	"projectsphere/backend/internal/auth"
	authdto "projectsphere/backend/internal/auth/dto"
	"projectsphere/backend/internal/organization/dto"
	"projectsphere/backend/internal/organization/repository"

	"github.com/google/uuid"
)

type Repository interface {
	GetOrganization(context.Context, uuid.UUID) (*ent.Tenant, error)
	UpdateOrganization(context.Context, uuid.UUID, string, string, string, string) (*ent.Tenant, error)
	ListUsers(context.Context, uuid.UUID, int, int, string) ([]*repository.ManagedUser, int, error)
	CreateUser(context.Context, uuid.UUID, string, string, string, string) (*repository.ManagedUser, error)
	UpdateUser(context.Context, uuid.UUID, uuid.UUID, string, string) (*repository.ManagedUser, error)
	ChangeUserRole(context.Context, uuid.UUID, uuid.UUID, string) (*repository.ManagedUser, error)
	DeactivateUser(context.Context, uuid.UUID, uuid.UUID) (*repository.ManagedUser, error)
	ActivateUser(context.Context, uuid.UUID, uuid.UUID) (*repository.ManagedUser, error)
}

type Service struct {
	repository Repository
}

func New(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) GetOrganization(ctx context.Context, principal authdto.Principal) (dto.OrganizationResponse, error) {
	tenantID, err := organizationAdminTenant(principal)
	if err != nil {
		return dto.OrganizationResponse{}, err
	}
	organization, err := s.repository.GetOrganization(ctx, tenantID)
	if err != nil {
		return dto.OrganizationResponse{}, publicOrInternal(err)
	}
	return organizationResponse(organization), nil
}

func (s *Service) UpdateOrganization(
	ctx context.Context,
	principal authdto.Principal,
	request dto.UpdateOrganizationRequest,
) (dto.OrganizationResponse, error) {
	if err := request.Validate(); err != nil {
		return dto.OrganizationResponse{}, auth.ErrInvalidRequest
	}
	tenantID, err := organizationAdminTenant(principal)
	if err != nil {
		return dto.OrganizationResponse{}, err
	}
	organization, err := s.repository.UpdateOrganization(
		ctx,
		tenantID,
		strings.TrimSpace(request.Name),
		strings.TrimSpace(request.ContactName),
		authdto.NormalizeEmail(request.ContactEmail),
		strings.TrimSpace(request.ContactPhone),
	)
	if err != nil {
		return dto.OrganizationResponse{}, publicOrInternal(err)
	}
	return organizationResponse(organization), nil
}

func (s *Service) ListUsers(
	ctx context.Context,
	principal authdto.Principal,
	page int,
	pageSize int,
	roleCode string,
) (dto.UserListResponse, error) {
	if err := dto.ValidatePagination(page, pageSize); err != nil {
		return dto.UserListResponse{}, auth.ErrInvalidRequest
	}
	if roleCode != "" && roleCode != auth.RoleProjectManager {
		return dto.UserListResponse{}, auth.ErrInvalidRequest
	}
	tenantID, err := organizationAdminTenant(principal)
	if err != nil {
		return dto.UserListResponse{}, err
	}
	offset := (page - 1) * pageSize
	users, total, err := s.repository.ListUsers(ctx, tenantID, offset, pageSize, roleCode)
	if err != nil {
		return dto.UserListResponse{}, publicOrInternal(err)
	}
	response := dto.UserListResponse{
		Users:    make([]dto.UserResponse, 0, len(users)),
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	}
	for _, managedUser := range users {
		itemResponse, err := userResponse(managedUser)
		if err != nil {
			return dto.UserListResponse{}, auth.Internal(err)
		}
		response.Users = append(response.Users, itemResponse)
	}
	return response, nil
}

func (s *Service) CreateUser(
	ctx context.Context,
	principal authdto.Principal,
	request dto.CreateUserRequest,
) (dto.UserResponse, error) {
	if err := request.Validate(); err != nil {
		return dto.UserResponse{}, auth.ErrInvalidRequest
	}
	tenantID, err := organizationAdminTenant(principal)
	if err != nil {
		return dto.UserResponse{}, err
	}
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		return dto.UserResponse{}, auth.Internal(err)
	}
	ctx = auditrepo.WithActor(ctx, principal.UserID)
	managedUser, err := s.repository.CreateUser(
		ctx,
		tenantID,
		strings.TrimSpace(request.Name),
		authdto.NormalizeEmail(request.Email),
		string(passwordHash),
		request.RoleCode,
	)
	if err != nil {
		return dto.UserResponse{}, publicOrInternal(err)
	}
	return userResponse(managedUser)
}

func (s *Service) UpdateUser(
	ctx context.Context,
	principal authdto.Principal,
	userID uuid.UUID,
	request dto.UpdateUserRequest,
) (dto.UserResponse, error) {
	if err := request.Validate(); err != nil {
		return dto.UserResponse{}, auth.ErrInvalidRequest
	}
	tenantID, err := organizationAdminTenant(principal)
	if err != nil {
		return dto.UserResponse{}, err
	}
	ctx = auditrepo.WithActor(ctx, principal.UserID)
	managedUser, err := s.repository.UpdateUser(
		ctx,
		tenantID,
		userID,
		strings.TrimSpace(request.Name),
		authdto.NormalizeEmail(request.Email),
	)
	if err != nil {
		return dto.UserResponse{}, publicOrInternal(err)
	}
	return userResponse(managedUser)
}

func (s *Service) ChangeUserRole(
	ctx context.Context,
	principal authdto.Principal,
	userID uuid.UUID,
	request dto.ChangeUserRoleRequest,
) (dto.UserResponse, error) {
	if err := request.Validate(); err != nil {
		return dto.UserResponse{}, auth.ErrInvalidRole
	}
	tenantID, err := organizationAdminTenant(principal)
	if err != nil {
		return dto.UserResponse{}, err
	}
	if userID == principal.UserID {
		return dto.UserResponse{}, auth.ErrForbidden
	}
	ctx = auditrepo.WithActor(ctx, principal.UserID)
	managedUser, err := s.repository.ChangeUserRole(ctx, tenantID, userID, request.RoleCode)
	if err != nil {
		return dto.UserResponse{}, publicOrInternal(err)
	}
	return userResponse(managedUser)
}

func (s *Service) DeactivateUser(
	ctx context.Context,
	principal authdto.Principal,
	userID uuid.UUID,
) (dto.UserResponse, error) {
	if userID == principal.UserID {
		return dto.UserResponse{}, auth.ErrForbidden
	}
	tenantID, err := organizationAdminTenant(principal)
	if err != nil {
		return dto.UserResponse{}, err
	}
	ctx = auditrepo.WithActor(ctx, principal.UserID)
	managedUser, err := s.repository.DeactivateUser(ctx, tenantID, userID)
	if err != nil {
		return dto.UserResponse{}, publicOrInternal(err)
	}
	return userResponse(managedUser)
}

func (s *Service) ActivateUser(
	ctx context.Context,
	principal authdto.Principal,
	userID uuid.UUID,
) (dto.UserResponse, error) {
	tenantID, err := organizationAdminTenant(principal)
	if err != nil {
		return dto.UserResponse{}, err
	}
	ctx = auditrepo.WithActor(ctx, principal.UserID)
	managedUser, err := s.repository.ActivateUser(ctx, tenantID, userID)
	if err != nil {
		return dto.UserResponse{}, publicOrInternal(err)
	}
	return userResponse(managedUser)
}

func organizationAdminTenant(principal authdto.Principal) (uuid.UUID, error) {
	if principal.Role != auth.RoleOrganizationAdmin || principal.TenantID == nil {
		return uuid.Nil, auth.ErrForbidden
	}
	return *principal.TenantID, nil
}

func organizationResponse(organization *ent.Tenant) dto.OrganizationResponse {
	return dto.OrganizationResponse{
		ID:           organization.ID,
		Slug:         organization.Slug,
		Name:         organization.Name,
		ContactName:  organization.ContactName,
		ContactEmail: organization.ContactEmail,
		ContactPhone: organization.ContactPhone,
		Status:       string(organization.Status),
		CreatedAt:    organization.CreatedAt,
		UpdatedAt:    organization.UpdatedAt,
	}
}

func userResponse(managedUser *repository.ManagedUser) (dto.UserResponse, error) {
	if managedUser == nil || managedUser.User == nil || managedUser.Membership == nil {
		return dto.UserResponse{}, errors.New("repository returned an incomplete organization user")
	}
	return dto.UserResponse{
		ID:               managedUser.User.ID,
		Name:             managedUser.User.Name,
		Email:            managedUser.User.Email,
		RoleCode:         managedUser.RoleCode,
		MembershipStatus: string(managedUser.Membership.Status),
		CreatedAt:        managedUser.User.CreatedAt,
		UpdatedAt:        managedUser.User.UpdatedAt,
	}, nil
}

func publicOrInternal(err error) error {
	var authError *auth.Error
	if errors.As(err, &authError) {
		return err
	}
	return auth.Internal(err)
}
