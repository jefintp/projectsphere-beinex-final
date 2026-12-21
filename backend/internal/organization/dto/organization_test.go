package dto

import (
	"testing"

	"projectsphere/backend/internal/auth"
)

func TestCreateUserRequestRejectsSuperAdminAndInvalidPasswords(t *testing.T) {
	base := CreateUserRequest{
		Name:     "Team Member",
		Email:    "member@example.com",
		Password: "long-enough-password",
		RoleCode: auth.RoleTeamMember,
	}
	if err := base.Validate(); err != nil {
		t.Fatalf("valid tenant user request rejected: %v", err)
	}

	base.RoleCode = auth.RoleSuperAdmin
	if err := base.Validate(); err == nil {
		t.Fatal("tenant user request accepted SUPER_ADMIN")
	}

	base.RoleCode = auth.RoleTeamMember
	base.Password = "short"
	if err := base.Validate(); err == nil {
		t.Fatal("tenant user request accepted a short password")
	}
}

func TestPaginationRejectsUnboundedValues(t *testing.T) {
	tests := []struct {
		page     int
		pageSize int
	}{
		{page: 0, pageSize: DefaultPageSize},
		{page: 1, pageSize: MaxPageSize + 1},
		{page: MaxPageNumber + 1, pageSize: 1},
	}
	for _, test := range tests {
		if err := ValidatePagination(test.page, test.pageSize); err == nil {
			t.Errorf("ValidatePagination(%d, %d) accepted out-of-range values", test.page, test.pageSize)
		}
	}
}
