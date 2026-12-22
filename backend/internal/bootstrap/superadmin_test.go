package bootstrap

import (
	"testing"
)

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
