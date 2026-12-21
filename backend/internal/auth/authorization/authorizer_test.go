package authorization

import (
	"context"
	"testing"

	"projectsphere/backend/internal/auth"
	"projectsphere/backend/internal/auth/dto"
)

func TestTenantProjectScopesDenySuperAdminAndMissingTenant(t *testing.T) {
	authorizer := New(nil)
	tests := []dto.Principal{
		{Role: auth.RoleSuperAdmin},
		{Role: auth.RoleProjectManager},
		{Role: "UNKNOWN_ROLE"},
	}

	for _, principal := range tests {
		if _, err := authorizer.ProjectsFor(context.Background(), principal); err != auth.ErrForbidden {
			t.Errorf("ProjectsFor(%q) error = %v, want forbidden", principal.Role, err)
		}
		if _, err := authorizer.TasksFor(context.Background(), principal); err != auth.ErrForbidden {
			t.Errorf("TasksFor(%q) error = %v, want forbidden", principal.Role, err)
		}
	}
}
