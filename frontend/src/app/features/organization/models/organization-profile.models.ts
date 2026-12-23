export interface OrganizationProfile {
  id: string;
  slug: string;
  name: string;
  contact_name: string;
  contact_email: string;
  contact_phone: string;
  status: 'ACTIVE' | 'INACTIVE';
  created_at: string;
  updated_at: string;
}

export interface UpdateOrganizationProfileRequest {
  name: string;
  contact_name: string;
  contact_email: string;
  contact_phone: string;
}

export interface OrganizationUser {
  id: string;
  name: string;
  email: string;
  role_code: string;
  membership_status: 'ACTIVE' | 'INACTIVE';
}

export interface OrganizationUserListResponse {
  users: OrganizationUser[];
  page: number;
  page_size: number;
  total: number;
}
