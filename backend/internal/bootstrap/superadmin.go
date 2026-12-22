package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"os"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"projectsphere/backend/ent"
	entuser "projectsphere/backend/ent/user"
)

const (
	DefaultName     = "ProjectSphere Super Admin"
	DefaultEmail    = "superadmin@projectsphere.local"
	DefaultPassword = "ChangeMe123!"
)

type SuperAdminConfig struct {
	Name     string
	Email    string
	Password string
}

func LoadSuperAdminConfig() (SuperAdminConfig, error) {
	config := SuperAdminConfig{
		Name:     envOrDefault("SUPER_ADMIN_NAME", DefaultName),
		Email:    strings.ToLower(strings.TrimSpace(envOrDefault("SUPER_ADMIN_EMAIL", DefaultEmail))),
		Password: envOrDefault("SUPER_ADMIN_PASSWORD", DefaultPassword),
	}
	if strings.TrimSpace(config.Name) == "" {
		return SuperAdminConfig{}, errors.New("SUPER_ADMIN_NAME must not be empty")
	}
	if _, err := mail.ParseAddress(config.Email); err != nil || strings.TrimSpace(config.Email) == "" {
		return SuperAdminConfig{}, errors.New("SUPER_ADMIN_EMAIL must be a valid email address")
	}
	if len(config.Password) < 12 || len(config.Password) > 72 {
		return SuperAdminConfig{}, errors.New("SUPER_ADMIN_PASSWORD must be between 12 and 72 characters")
	}
	return config, nil
}

func EnsureSuperAdmin(ctx context.Context, client *ent.Client, config SuperAdminConfig) (created bool, err error) {
	exists, err := client.User.Query().
		Where(entuser.PlatformRoleNotNil(), entuser.PlatformRoleEQ(entuser.PlatformRoleSUPER_ADMIN)).
		Exist(ctx)
	if err != nil {
		return false, fmt.Errorf("check for existing Super Admin: %w", err)
	}
	if exists {
		return false, nil
	}
	if err := CreateSuperAdmin(ctx, client, config); err != nil {
		return false, err
	}
	return true, nil
}

func CreateSuperAdmin(ctx context.Context, client *ent.Client, config SuperAdminConfig) error {
	config.Email = strings.ToLower(strings.TrimSpace(config.Email))
	config.Name = strings.TrimSpace(config.Name)
	if _, err := mail.ParseAddress(config.Email); err != nil || config.Email == "" {
		return errors.New("Super Admin email must be valid")
	}
	if config.Name == "" {
		return errors.New("Super Admin name must not be empty")
	}
	if len(config.Password) < 12 || len(config.Password) > 72 {
		return errors.New("Super Admin password must be between 12 and 72 characters")
	}

	emailExists, err := client.User.Query().Where(entuser.EmailEQ(config.Email)).Exist(ctx)
	if err != nil {
		return fmt.Errorf("check Super Admin email: %w", err)
	}
	if emailExists {
		return fmt.Errorf("cannot create Super Admin: email %q already belongs to another user", config.Email)
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(config.Password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash Super Admin password: %w", err)
	}
	if _, err := client.User.Create().
		SetName(config.Name).
		SetEmail(config.Email).
		SetPasswordHash(string(passwordHash)).
		SetPlatformRole(entuser.PlatformRoleSUPER_ADMIN).
		SetIsActive(true).
		Save(ctx); err != nil {
		return fmt.Errorf("create Super Admin: %w", err)
	}
	return nil
}

func envOrDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
