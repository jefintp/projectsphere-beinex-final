package auth

const (
	RoleSuperAdmin        = "SUPER_ADMIN"
	RoleOrganizationAdmin = "ORGANIZATION_ADMIN"
	RoleProjectManager    = "PROJECT_MANAGER"
	RoleTeamMember        = "TEAM_MEMBER"
)

func IsTenantRole(role string) bool {
	switch role {
	case RoleOrganizationAdmin, RoleProjectManager, RoleTeamMember:
		return true
	default:
		return false
	}
}
