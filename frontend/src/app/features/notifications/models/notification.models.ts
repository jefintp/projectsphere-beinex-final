export type NotificationEventType =
  'SYSTEM' | 'TASK_ASSIGNED' | 'TASK_REASSIGNED' | 'TASK_STATUS_CHANGED' | 'TASK_COMMENTED' | 'PROJECT_MEMBER_ADDED';

export interface Notification {
  id: string;
  event_type: NotificationEventType;
  message: string;
  is_read: boolean;
  task_id?: string;
  project_id?: string;
  created_at: string;
  updated_at: string;
}

export interface NotificationListResponse {
  notifications: Notification[];
  unread_count: number;
  page: number;
  page_size: number;
  total: number;
}

export interface MarkAllNotificationsReadResponse {
  updated_count: number;
}
