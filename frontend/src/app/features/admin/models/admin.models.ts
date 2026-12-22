export interface Organization {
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

export interface OrganizationsResponse {
  organizations: Organization[];
}

export interface AuditLog {
  id: string;
  action: string;
  entity_type: string;
  entity_id: string;
  tenant_id?: string;
  actor_user_id?: string;
  actor_membership_id?: string;
  created_at: string;
}

export interface AuditLogListResponse {
  logs: AuditLog[];
  page: number;
  page_size: number;
  total: number;
}

export interface CreateOrganizationRequest {
  name: string;
  contact_name: string;
  contact_email: string;
  contact_phone: string;
  admin_name: string;
  admin_email: string;
  admin_password: string;
}
