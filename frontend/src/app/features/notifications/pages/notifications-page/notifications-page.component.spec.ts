import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { of } from 'rxjs';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { NotificationsApiService } from '../../data/notifications-api.service';
import type { NotificationListResponse } from '../../models/notification.models';
import { NotificationsPageComponent } from './notifications-page.component';

describe('NotificationsPageComponent', () => {
  const unreadCount = signal(1);
  const response: NotificationListResponse = {
    notifications: [
      {
        id: 'notice-1',
        event_type: 'TASK_ASSIGNED',
        message: 'You were assigned task "Review onboarding".',
        is_read: false,
        task_id: 'task-1',
        created_at: '2026-07-01T10:00:00Z',
        updated_at: '2026-07-01T10:00:00Z',
      },
    ],
    unread_count: 1,
    page: 1,
    page_size: 20,
    total: 1,
  };
  const api = {
    unreadCount: unreadCount.asReadonly(),
    listNotifications: vi.fn(() => of(response)),
    markRead: vi.fn(() => of({ ...response.notifications[0], is_read: true })),
    markAllRead: vi.fn(() => {
      unreadCount.set(0);
      return of({ updated_count: 1 });
    }),
  };

  beforeEach(() => {
    unreadCount.set(1);
    TestBed.configureTestingModule({
      providers: [provideRouter([]), { provide: NotificationsApiService, useValue: api }],
    });
  });

  afterEach(() => {
    vi.clearAllMocks();
  });

  it('loads the current user notifications and unread count', () => {
    const fixture = TestBed.createComponent(NotificationsPageComponent);
    fixture.detectChanges();

    expect(api.listNotifications).toHaveBeenCalledWith(1, 20, false);
    expect(fixture.nativeElement.textContent).toContain('1 unread');
    expect(fixture.nativeElement.textContent).toContain('You were assigned task');
    expect(fixture.nativeElement.textContent).toContain('Open task');
    fixture.destroy();
  });

  it('marks all notifications read and updates the visible state', () => {
    const fixture = TestBed.createComponent(NotificationsPageComponent);
    fixture.detectChanges();

    const markAllButton = fixture.nativeElement.querySelector('.mark-all') as HTMLButtonElement;
    markAllButton.click();
    fixture.detectChanges();

    expect(api.markAllRead).toHaveBeenCalledOnce();
    expect(unreadCount()).toBe(0);
    expect(fixture.nativeElement.textContent).toContain('All notifications have been marked as read.');
    expect(fixture.nativeElement.querySelector('.notification-card-unread')).toBeNull();
    fixture.destroy();
  });
});
