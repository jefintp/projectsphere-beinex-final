export type UserRole = 'SUPER_ADMIN' | 'ORGANIZATION_ADMIN' | 'PROJECT_MANAGER' | 'TEAM_MEMBER';

export interface AuthenticatedUser {
  id: string;
  name: string;
  email: string;
  role: UserRole;
  tenant_id?: string;
  organization_name?: string;
}

export interface LoginRequest {
  email: string;
  password: string;
}

export interface ChangePasswordRequest {
  current_password: string;
  new_password: string;
}

export interface RegistrationRequest {
  organization_name: string;
  admin_name: string;
  email: string;
  password: string;
}

export interface AuthResponse {
  access_token: string;
  token_type: string;
  expires_in: number;
  user: AuthenticatedUser;
}

export interface AuthenticatedProfileResponse {
  user: AuthenticatedUser;
}
