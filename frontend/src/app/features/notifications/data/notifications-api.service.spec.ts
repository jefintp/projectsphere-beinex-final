import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { API_BASE_URL } from '../../../core/api/api-base-url';
import { NotificationsApiService } from './notifications-api.service';

describe('NotificationsApiService', () => {
  let api: NotificationsApiService;
  let http: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        { provide: API_BASE_URL, useValue: 'http://localhost:8080' },
      ],
    });
    api = TestBed.inject(NotificationsApiService);
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('lists notifications with pagination and updates the unread count', () => {
    api.listNotifications(2, 5).subscribe();

    const request = http.expectOne('http://localhost:8080/api/v1/notifications?page=2&page_size=5');
    expect(request.request.method).toBe('GET');
    expect(request.request.params.has('tenant_id')).toBe(false);
    request.flush({
      notifications: [
        {
          id: 'notice-1',
          event_type: 'TASK_ASSIGNED',
          message: 'A task was assigned to you.',
          is_read: false,
          task_id: 'task-1',
          created_at: '2026-07-01T10:00:00Z',
          updated_at: '2026-07-01T10:00:00Z',
        },
      ],
      unread_count: 7,
      page: 2,
      page_size: 5,
      total: 14,
    });

    expect(api.unreadCount()).toBe(7);
  });

  it('marks a notification read and decrements the known unread count', () => {
    api.listNotifications().subscribe();
    http
      .expectOne((request) => request.url.endsWith('/api/v1/notifications'))
      .flush({
        notifications: [
          {
            id: 'notice-1',
            event_type: 'TASK_COMMENTED',
            message: 'A task has a new comment.',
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
      });

    api.markRead('notice-1').subscribe();
    const request = http.expectOne('http://localhost:8080/api/v1/notifications/notice-1/read');
    expect(request.request.method).toBe('PATCH');
    request.flush({
      notification: {
        id: 'notice-1',
        event_type: 'TASK_COMMENTED',
        message: 'A task has a new comment.',
        is_read: true,
        task_id: 'task-1',
        created_at: '2026-07-01T10:00:00Z',
        updated_at: '2026-07-01T10:00:00Z',
      },
    });

    expect(api.unreadCount()).toBe(0);
  });

  it('marks all read and resets the unread count', () => {
    api.listNotifications().subscribe();
    http
      .expectOne((request) => request.url.endsWith('/api/v1/notifications'))
      .flush({
        notifications: [],
        unread_count: 12,
        page: 1,
        page_size: 20,
        total: 12,
      });

    api.markAllRead().subscribe();
    const request = http.expectOne('http://localhost:8080/api/v1/notifications/read-all');
    expect(request.request.method).toBe('PATCH');
    request.flush({ updated_count: 12 });

    expect(api.unreadCount()).toBe(0);
  });
});
