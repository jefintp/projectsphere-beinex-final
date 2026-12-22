package bootstrap

import (
	"testing"
)

func TestCreateSuperAdminRejectsInvalidConfig(t *testing.T) {
	tests := []struct {
		name   string
		config SuperAdminConfig
	}{
		{
			name:   "invalid email",
			config: SuperAdminConfig{Name: "Platform Admin", Email: "not-an-email", Password: "strong-password-123"},
		},
		{
			name:   "blank name",
			config: SuperAdminConfig{Name: " ", Email: "admin@example.com", Password: "strong-password-123"},
		},
		{
			name:   "short password",
			config: SuperAdminConfig{Name: "Platform Admin", Email: "admin@example.com", Password: "short"},
		},
		{
			name:   "long password",
			config: SuperAdminConfig{Name: "Platform Admin", Email: "admin@example.com", Password: string(make([]byte, 73))},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := CreateSuperAdmin(t.Context(), nil, test.config); err == nil {
				t.Fatal("CreateSuperAdmin() error = nil, want validation error")
			}
		})
	}
}

func TestLoadSuperAdminConfigUsesDefaults(t *testing.T) {
	t.Setenv("SUPER_ADMIN_NAME", "")
	t.Setenv("SUPER_ADMIN_EMAIL", "")
	t.Setenv("SUPER_ADMIN_PASSWORD", "")

	config, err := LoadSuperAdminConfig()
	if err != nil {
		t.Fatalf("LoadSuperAdminConfig() error = %v", err)
	}
	if config.Name != DefaultName || config.Email != DefaultEmail || config.Password != DefaultPassword {
		t.Fatalf("unexpected default config: %+v", config)
	}
}

func TestLoadSuperAdminConfigUsesEnvironment(t *testing.T) {
	t.Setenv("SUPER_ADMIN_NAME", "Initial Admin")
	t.Setenv("SUPER_ADMIN_EMAIL", "Initial.Admin@Example.com")
	t.Setenv("SUPER_ADMIN_PASSWORD", "a-secure-bootstrap-password")

	config, err := LoadSuperAdminConfig()
	if err != nil {
		t.Fatalf("LoadSuperAdminConfig() error = %v", err)
	}
	if config.Email != "initial.admin@example.com" {
		t.Fatalf("email = %q, want normalized email", config.Email)
	}
}
