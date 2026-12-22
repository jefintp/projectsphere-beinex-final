package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
	"projectsphere/backend/ent"
	"projectsphere/backend/ent/membership"
	"projectsphere/backend/ent/tenant"
	"projectsphere/backend/ent/user"
	"projectsphere/backend/internal/auth"
	"projectsphere/backend/internal/auth/dto"
	"projectsphere/backend/internal/auth/repository"
	"projectsphere/backend/internal/auth/token"

	"github.com/google/uuid"
)

type registrationRepository struct {
	email        string
	contactName  string
	contactEmail string
	contactPhone string
	passwordHash string
	registerErr  error
	account      *repository.Account
	findErr      error
	sessionID    uuid.UUID
	sessionUser  uuid.UUID
	sessionUntil time.Time
	sessionErr   error
	currentHash  string
	passwordUser dto.Principal
	oldHash      string
	newHash      string
	changeAt     time.Time
	changeErr    error
}

func (r *registrationRepository) Register(
	_ context.Context,
	_ string,
	_ string,
	contactName string,
	contactEmail string,
	contactPhone string,
	_ string,
	email string,
	passwordHash string,
) (repository.Registration, error) {
	r.email = email
	r.contactName = contactName
	r.contactEmail = contactEmail
	r.contactPhone = contactPhone
	r.passwordHash = passwordHash
	if r.registerErr != nil {
		return repository.Registration{}, r.registerErr
	}
	return repository.Registration{
		UserID:      uuid.New(),
		TenantID:    uuid.New(),
		UserName:    "Admin User",
		Email:       email,
		TenantName:  "Example Org",
		InitialRole: "ORGANIZATION_ADMIN",
	}, nil
}

func (r *registrationRepository) FindAccountByEmail(_ context.Context, email string) (*repository.Account, error) {
	r.email = email
	return r.account, r.findErr
}

func (r *registrationRepository) CreateSession(
	_ context.Context,
	sessionID, userID uuid.UUID,
	expiresAt time.Time,
) error {
	r.sessionID = sessionID
	r.sessionUser = userID
	r.sessionUntil = expiresAt
	return r.sessionErr
}

func (r *registrationRepository) PasswordHash(context.Context, uuid.UUID) (string, error) {
	return r.currentHash, nil
}

func (r *registrationRepository) ChangePassword(
	_ context.Context,
	principal dto.Principal,
	currentHash string,
	newHash string,
	at time.Time,
) error {
	r.passwordUser = principal
	r.oldHash = currentHash
	r.newHash = newHash
	r.changeAt = at
	return r.changeErr
}

func (*registrationRepository) ResolveSession(context.Context, dto.TokenClaims) (dto.Principal, error) {
	return dto.Principal{}, nil
}

func (*registrationRepository) RevokeSession(context.Context, dto.Principal, time.Time) error {
	return nil
}

func TestRegisterNormalizesEmailAndStoresOnlyPasswordHash(t *testing.T) {
	repository := &registrationRepository{}
	manager, err := token.NewManager([]byte("0123456789abcdef0123456789abcdef"), "projectsphere-test", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	authService := New(repository, manager)

	profile, err := authService.Register(context.Background(), dto.RegisterRequest{
		OrganizationName: "Example Org",
		ContactName:      "Taylor Admin",
		ContactEmail:     " ADMIN@EXAMPLE.COM ",
		ContactPhone:     "555-0101",
		AdminName:        "Admin User",
		Email:            " Admin@Example.com ",
		Password:         "long-enough-password",
	})
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if repository.email != "admin@example.com" {
		t.Fatalf("email stored = %q, want normalized email", repository.email)
	}
	if repository.contactName != "Taylor Admin" || repository.contactEmail != "admin@example.com" ||
		repository.contactPhone != "555-0101" {
		t.Fatalf("organization contact details were not normalized: %+v", repository)
	}
	if repository.passwordHash == "long-enough-password" {
		t.Fatal("Register() passed the plaintext password to the repository")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(repository.passwordHash), []byte("long-enough-password")); err != nil {
		t.Fatalf("stored hash does not verify the submitted password: %v", err)
	}
	if profile.Role != "ORGANIZATION_ADMIN" || profile.TenantID == nil {
		t.Fatalf("registration profile lacks the initial organization role: %+v", profile)
	}
}

func TestRegisterRejectsMissingFieldsAndMapsDuplicateRegistration(t *testing.T) {
	manager, err := token.NewManager([]byte("0123456789abcdef0123456789abcdef"), "projectsphere-test", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	repo := &registrationRepository{}
	authService := New(repo, manager)

	if _, err := authService.Register(context.Background(), dto.RegisterRequest{}); err != auth.ErrInvalidRequest {
		t.Fatalf("Register() error for missing fields = %v, want invalid request", err)
	}
	if repo.email != "" {
		t.Fatal("repository was called for a registration with missing fields")
	}

	repo.registerErr = auth.ErrConflict
	_, err = authService.Register(context.Background(), dto.RegisterRequest{
		OrganizationName: "Example Org",
		AdminName:        "Admin User",
		Email:            "admin@example.com",
		Password:         "long-enough-password",
	})
	if err != auth.ErrConflict {
		t.Fatalf("Register() duplicate error = %v, want conflict", err)
	}
}

func TestLoginIssuesTokenFromStoredIdentityAndHidesPasswordData(t *testing.T) {
	password := "long-enough-password"
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	tenantID := uuid.New()
	account := &repository.Account{
		User: &ent.User{
			ID:           uuid.New(),
			Name:         "Team Member",
			Email:        "member@example.com",
			PasswordHash: string(passwordHash),
			IsActive:     true,
		},
		Memberships: []*ent.Membership{{
			TenantID: tenantID,
			Status:   membership.StatusACTIVE,
			Edges: ent.MembershipEdges{
				Tenant: &ent.Tenant{ID: tenantID, Name: "Example Org", Status: tenant.StatusACTIVE},
				Role:   &ent.Role{Code: "TEAM_MEMBER"},
			},
		}},
	}
	repo := &registrationRepository{account: account}
	manager, err := token.NewManager([]byte("0123456789abcdef0123456789abcdef"), "projectsphere-test", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	authService := New(repo, manager)

	response, err := authService.Login(context.Background(), dto.LoginRequest{
		Email:    " MEMBER@Example.com ",
		Password: password,
	})
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}
	if repo.email != "member@example.com" || repo.sessionUser != account.User.ID ||
		repo.sessionID == uuid.Nil || repo.sessionUntil.IsZero() {
		t.Fatal("login did not use normalized email and persist a server-issued session")
	}
	claims, err := manager.Parse(response.AccessToken)
	if err != nil {
		t.Fatalf("Parse(login token) error = %v", err)
	}
	if claims.Subject != account.User.ID.String() || claims.Role != "TEAM_MEMBER" ||
		claims.TenantID == nil || *claims.TenantID != tenantID || claims.ID != repo.sessionID.String() {
		t.Fatalf("JWT claims did not match the stored account identity: %+v", claims)
	}
	if response.User.Role != "TEAM_MEMBER" || response.User.TenantID == nil ||
		*response.User.TenantID != tenantID {
		t.Fatalf("login response has unexpected profile: %+v", response.User)
	}
	encoded, err := json.Marshal(response)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ToLower(string(encoded)), "password") ||
		strings.Contains(string(encoded), string(passwordHash)) {
		t.Fatalf("login response exposed password data: %s", encoded)
	}
}

func TestLoginRejectsInvalidCredentialsAndRepositoryFailures(t *testing.T) {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte("long-enough-password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	repo := &registrationRepository{account: &repository.Account{User: &ent.User{
		ID: uuid.New(), Email: "member@example.com", PasswordHash: string(passwordHash), IsActive: true,
	}}}
	manager, err := token.NewManager([]byte("0123456789abcdef0123456789abcdef"), "projectsphere-test", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	authService := New(repo, manager)

	_, err = authService.Login(context.Background(), dto.LoginRequest{
		Email: "member@example.com", Password: "wrong-password",
	})
	if err != auth.ErrInvalidLogin {
		t.Fatalf("Login() wrong-password error = %v, want invalid credentials", err)
	}
	if repo.sessionID != uuid.Nil {
		t.Fatal("login created a session for invalid credentials")
	}

	repo.findErr = errors.New("database unavailable")
	_, err = authService.Login(context.Background(), dto.LoginRequest{
		Email: "member@example.com", Password: "long-enough-password",
	})
	var publicError *auth.Error
	if !errors.As(err, &publicError) || publicError.Status != 500 ||
		publicError.Message != auth.ErrInternal.Message {
		t.Fatalf("Login() repository failure = %v, want generic internal error", err)
	}
}

func TestChangePasswordVerifiesAndStoresOnlyNewPasswordHash(t *testing.T) {
	currentPassword := "current-password-123"
	newPassword := "new-password-1234"
	currentHash, err := bcrypt.GenerateFromPassword([]byte(currentPassword), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	repo := &registrationRepository{currentHash: string(currentHash)}
	manager, err := token.NewManager([]byte("0123456789abcdef0123456789abcdef"), "projectsphere-test", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	authService := New(repo, manager)
	principal := dto.Principal{UserID: uuid.New(), SessionID: uuid.New()}

	err = authService.ChangePassword(context.Background(), principal, dto.ChangePasswordRequest{
		CurrentPassword: currentPassword,
		NewPassword:     newPassword,
	})
	if err != nil {
		t.Fatalf("ChangePassword() error = %v", err)
	}
	if repo.passwordUser.UserID != principal.UserID || repo.passwordUser.SessionID != principal.SessionID {
		t.Fatalf("ChangePassword() principal = %+v, want caller identity", repo.passwordUser)
	}
	if repo.newHash == "" || repo.newHash == newPassword {
		t.Fatal("ChangePassword() did not pass a password hash to the repository")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(repo.newHash), []byte(newPassword)); err != nil {
		t.Fatalf("stored hash does not verify the new password: %v", err)
	}
	if repo.oldHash != string(currentHash) || repo.changeAt.IsZero() {
		t.Fatal("ChangePassword() did not pass the verified current hash and timestamp")
	}
}

func TestChangePasswordRejectsWrongCurrentPasswordAndInvalidRequest(t *testing.T) {
	currentHash, err := bcrypt.GenerateFromPassword([]byte("current-password-123"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	repo := &registrationRepository{currentHash: string(currentHash)}
	manager, err := token.NewManager([]byte("0123456789abcdef0123456789abcdef"), "projectsphere-test", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	authService := New(repo, manager)

	err = authService.ChangePassword(context.Background(), dto.Principal{UserID: uuid.New()}, dto.ChangePasswordRequest{
		CurrentPassword: "wrong-current-password",
		NewPassword:     "new-password-1234",
	})
	if err != auth.ErrCurrentPassword {
		t.Fatalf("ChangePassword() wrong current password error = %v, want current-password error", err)
	}
	if repo.newHash != "" {
		t.Fatal("ChangePassword() changed password after incorrect current password")
	}

	err = authService.ChangePassword(context.Background(), dto.Principal{UserID: uuid.New()}, dto.ChangePasswordRequest{
		CurrentPassword: "current-password-123",
		NewPassword:     "short",
	})
	if err != auth.ErrInvalidRequest {
		t.Fatalf("ChangePassword() invalid request error = %v, want invalid request", err)
	}
}

func TestActiveIdentityRejectsInactiveAndAmbiguousTenantMemberships(t *testing.T) {
	activeMembership := func(tenantStatus tenant.Status) *ent.Membership {
		return &ent.Membership{
			Status:   membership.StatusACTIVE,
			TenantID: uuid.New(),
			Edges: ent.MembershipEdges{
				Tenant: &ent.Tenant{Status: tenantStatus},
				Role:   &ent.Role{Code: "TEAM_MEMBER"},
			},
		}
	}

	inactiveTenant := &repository.Account{
		User:        &ent.User{},
		Memberships: []*ent.Membership{activeMembership(tenant.StatusINACTIVE)},
	}
	if _, _, _, err := activeIdentity(inactiveTenant); err != auth.ErrInvalidLogin {
		t.Fatalf("inactive tenant login error = %v, want invalid credentials", err)
	}

	multipleTenants := &repository.Account{
		User: &ent.User{},
		Memberships: []*ent.Membership{
			activeMembership(tenant.StatusACTIVE),
			activeMembership(tenant.StatusACTIVE),
		},
	}
	if _, _, _, err := activeIdentity(multipleTenants); err != auth.ErrTenantContext {
		t.Fatalf("multi-tenant login error = %v, want organization selection error", err)
	}

	platformRole := user.PlatformRoleSUPER_ADMIN
	superAdmin := &repository.Account{User: &ent.User{PlatformRole: &platformRole}}
	roleCode, tenantID, _, err := activeIdentity(superAdmin)
	if err != nil || roleCode != "SUPER_ADMIN" || tenantID != nil {
		t.Fatalf("super admin identity = (%q, %v, %v), want platform-only identity", roleCode, tenantID, err)
	}
}
