export interface SuperAdminMetrics {
  total_organizations: number;
  active_organizations: number;
  inactive_organizations: number;
}

export interface OrganizationAdminMetrics {
  total_users: number;
  organization_admins: number;
  project_managers: number;
  team_members: number;
  total_projects: number;
  total_tasks: number;
  completed_tasks: number;
  in_progress_tasks: number;
  pending_tasks: number;
  overdue_tasks: number;
  recent_activity: DashboardActivity[];
}

export interface DashboardActivity {
  action: string;
  entity_type: string;
  actor_name: string;
  occurred_at: string;
}

export interface ProjectManagerMetrics {
  managed_projects: number;
  project_progress: ProjectProgress[];
  tasks_assigned_to_team_members: number;
  overdue_tasks: number;
  pending_tasks: number;
}

export interface ProjectProgress {
  id: string;
  name: string;
  total_tasks: number;
  completed_tasks: number;
  percent: number;
}

export interface TeamMemberMetrics {
  assigned_tasks: number;
  in_progress_tasks: number;
  completed_tasks: number;
  overdue_tasks: number;
  upcoming_deadline_count: number;
  upcoming_deadlines: UpcomingDeadline[];
}

export interface UpcomingDeadline {
  id: string;
  title: string;
  project: string;
  due_date: string;
}

export type DashboardResponse =
  | { role: 'SUPER_ADMIN'; super_admin: SuperAdminMetrics }
  | { role: 'ORGANIZATION_ADMIN'; organization_admin: OrganizationAdminMetrics }
  | { role: 'PROJECT_MANAGER'; project_manager: ProjectManagerMetrics }
  | { role: 'TEAM_MEMBER'; team_member: TeamMemberMetrics };
