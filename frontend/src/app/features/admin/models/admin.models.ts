export interface Organization {
  id: string;
  slug: string;
  name: string;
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
