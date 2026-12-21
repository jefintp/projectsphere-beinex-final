import { HttpClient, HttpParams } from '@angular/common/http';
import { inject, Injectable, signal } from '@angular/core';
import { map, Observable, tap } from 'rxjs';
import { API_BASE_URL } from '../../../core/api/api-base-url';
import type {
  MarkAllNotificationsReadResponse,
  Notification,
  NotificationListResponse,
} from '../models/notification.models';

@Injectable({ providedIn: 'root' })
export class NotificationsApiService {
  private readonly http = inject(HttpClient);
  private readonly notificationsUrl = `${inject(API_BASE_URL).replace(/\/+$/, '')}/api/v1/notifications`;
  private readonly unreadCountState = signal(0);
  private unreadNotificationIds = new Set<string>();

  readonly unreadCount = this.unreadCountState.asReadonly();

  listNotifications(page = 1, pageSize = 20, appendUnread = false): Observable<NotificationListResponse> {
    const params = new HttpParams().set('page', page).set('page_size', pageSize);
    return this.http.get<NotificationListResponse>(this.notificationsUrl, { params }).pipe(
      tap((response) => {
        this.unreadCountState.set(response.unread_count);
        const pageUnreadIds = response.notifications
          .filter((notification) => !notification.is_read)
          .map((notification) => notification.id);
        this.unreadNotificationIds = appendUnread
          ? new Set([...this.unreadNotificationIds, ...pageUnreadIds])
          : new Set(pageUnreadIds);
      }),
    );
  }

  markRead(notificationId: string): Observable<Notification> {
    return this.http
      .patch<{ notification: Notification }>(
        `${this.notificationsUrl}/${encodeURIComponent(notificationId)}/read`,
        null,
      )
      .pipe(
        map((response) => response.notification),
        tap((notification) => {
          if (notification.is_read && this.unreadNotificationIds.delete(notification.id)) {
            this.unreadCountState.update((count) => Math.max(0, count - 1));
          }
        }),
      );
  }

  markAllRead(): Observable<MarkAllNotificationsReadResponse> {
    return this.http.patch<MarkAllNotificationsReadResponse>(`${this.notificationsUrl}/read-all`, null).pipe(
      tap(() => {
        this.unreadNotificationIds.clear();
        this.unreadCountState.set(0);
      }),
    );
  }
}
