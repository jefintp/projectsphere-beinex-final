export type TaskStatus = 'TODO' | 'IN_PROGRESS' | 'REVIEW' | 'COMPLETED' | 'BLOCKED';
export type WritableTaskStatus = Exclude<TaskStatus, 'BLOCKED'>;
export type TaskPriority = 'LOW' | 'MEDIUM' | 'HIGH' | 'URGENT';
export type TaskSortField = 'title' | 'created_at' | 'updated_at' | 'due_date' | 'status' | 'priority';

export interface TaskUser {
  id: string;
  name: string;
  email: string;
}

export interface Task {
  id: string;
  tenant_id: string;
  project_id: string;
  title: string;
  description: string;
  status: TaskStatus;
  priority: TaskPriority;
  due_date?: string;
  assigned_user_id?: string;
  assigned_user?: TaskUser;
  created_by?: TaskUser;
  created_at: string;
  updated_at: string;
}

export interface TaskListQuery {
  q?: string;
  project_id?: string;
  status?: TaskStatus;
  priority?: TaskPriority;
  assigned_user_id?: string;
  due_after?: string;
  due_before?: string;
  sort_by: TaskSortField;
  sort_order: 'asc' | 'desc';
  page: number;
  page_size: number;
}

export interface TaskListResponse {
  tasks: Task[];
  page: number;
  page_size: number;
  total: number;
}

export interface CreateTaskRequest {
  project_id: string;
  title: string;
  description: string;
  priority: TaskPriority;
  due_date?: string;
  assigned_user_id?: string;
}

export interface UpdateTaskRequest {
  title: string;
  description: string;
  priority: TaskPriority;
  due_date?: string;
}

export interface TaskStatusRequest {
  status: WritableTaskStatus;
}
