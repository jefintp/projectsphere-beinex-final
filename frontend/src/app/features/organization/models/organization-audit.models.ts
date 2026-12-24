export interface OrganizationAuditLog {
  id: string;
  action: string;
  entity_type: string;
  entity_id: string;
  tenant_id?: string;
  actor_user_id?: string;
  actor_membership_id?: string;
  actor_name: string;
  created_at: string;
}

export interface OrganizationAuditLogListResponse {
  logs: OrganizationAuditLog[];
  page: number;
  page_size: number;
  total: number;
}
