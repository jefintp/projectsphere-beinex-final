export type TenantRole = 'ORGANIZATION_ADMIN' | 'PROJECT_MANAGER' | 'TEAM_MEMBER';
export type MembershipStatus = 'ACTIVE' | 'INACTIVE';

export interface OrganizationUser {
  id: string;
  name: string;
  email: string;
  role_code: TenantRole;
  membership_status: MembershipStatus;
  created_at: string;
  updated_at: string;
}

export interface OrganizationUserListResponse {
  users: OrganizationUser[];
  page: number;
  page_size: number;
  total: number;
}

export interface CreateOrganizationUserRequest {
  name: string;
  email: string;
  password: string;
  role_code: TenantRole;
}

export interface UpdateOrganizationUserRequest {
  name: string;
  email: string;
}
