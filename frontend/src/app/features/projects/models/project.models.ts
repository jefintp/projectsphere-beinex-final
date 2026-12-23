export type ProjectStatus = 'PLANNED' | 'ACTIVE' | 'ON_HOLD' | 'COMPLETED' | 'ARCHIVED';
export type ProjectPriority = 'LOW' | 'MEDIUM' | 'HIGH' | 'URGENT';

export interface UserSummary {
  id: string;
  name: string;
  email: string;
}

export interface Project {
  id: string;
  tenant_id: string;
  name: string;
  description: string;
  status: ProjectStatus;
  priority: ProjectPriority;
  start_date?: string;
  end_date?: string;
  project_managers?: UserSummary[];
  created_by?: UserSummary;
  created_at: string;
  updated_at: string;
}

export interface ProjectListResponse {
  projects: Project[];
  page: number;
  page_size: number;
  total: number;
}

export interface ProjectListQuery {
  q?: string;
  status?: ProjectStatus;
  priority?: ProjectPriority;
  sort_by: 'name' | 'created_at' | 'updated_at' | 'start_date' | 'priority';
  sort_order: 'asc' | 'desc';
  page: number;
  page_size: number;
}

export interface ProjectRequest {
  name: string;
  description: string;
  project_manager_id?: string;
  status: ProjectStatus;
  priority: ProjectPriority;
  start_date?: string;
  end_date?: string;
}

export interface ProjectMember {
  id: string;
  user: UserSummary;
  role_code: string;
  status: string;
  joined_at: string;
}

export interface ProjectMemberListResponse {
  members: ProjectMember[];
  page: number;
  page_size: number;
  total: number;
}

export interface AddProjectMemberResponse {
  member: ProjectMember;
}

export interface EligibleMember {
  user: UserSummary;
  role_code: string;
}

export interface EligibleMemberListResponse {
  users: EligibleMember[];
  page: number;
  page_size: number;
  total: number;
}

export interface Task {
  id: string;
  project_id: string;
  title: string;
  description: string;
  status: 'TODO' | 'IN_PROGRESS' | 'REVIEW' | 'COMPLETED' | 'BLOCKED';
  priority: 'LOW' | 'MEDIUM' | 'HIGH' | 'URGENT';
  due_date?: string;
  assigned_user?: UserSummary;
}

export interface TaskListResponse {
  tasks: Task[];
  page: number;
  page_size: number;
  total: number;
}
