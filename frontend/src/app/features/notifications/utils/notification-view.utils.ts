import type { Notification, NotificationEventType } from '../models/notification.models';

export function notificationEventLabel(eventType: NotificationEventType): string {
  switch (eventType) {
    case 'TASK_ASSIGNED':
      return 'Task assigned';
    case 'TASK_REASSIGNED':
      return 'Task reassigned';
    case 'TASK_STATUS_CHANGED':
      return 'Task status changed';
    case 'TASK_COMMENTED':
      return 'New task comment';
    case 'PROJECT_MEMBER_ADDED':
      return 'Project membership';
    default:
      return 'Notification';
  }
}

export function notificationResourceUrl(notification: Notification): string {
  if (notification.task_id) {
    return `/tasks/${encodeURIComponent(notification.task_id)}`;
  }
  if (notification.project_id) {
    return `/projects/${encodeURIComponent(notification.project_id)}`;
  }
  return '/notifications';
}
