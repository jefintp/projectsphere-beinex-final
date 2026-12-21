import { DatePipe } from '@angular/common';
import { ChangeDetectionStrategy, Component, DestroyRef, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { Router } from '@angular/router';
import { finalize } from 'rxjs';
import { NotificationsApiService } from '../../data/notifications-api.service';
import type { Notification } from '../../models/notification.models';
import { notificationEventLabel, notificationResourceUrl } from '../../utils/notification-view.utils';

@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [DatePipe],
  selector: 'app-notifications-page',
  styleUrl: './notifications-page.component.scss',
  templateUrl: './notifications-page.component.html',
})
export class NotificationsPageComponent {
  private readonly api = inject(NotificationsApiService);
  private readonly destroyRef = inject(DestroyRef);
  private readonly router = inject(Router);

  protected readonly notifications = signal<Notification[]>([]);
  protected readonly loading = signal(false);
  protected readonly markingAll = signal(false);
  protected readonly markingID = signal<string | null>(null);
  protected readonly error = signal<string | null>(null);
  protected readonly success = signal<string | null>(null);
  protected readonly page = signal(1);
  protected readonly pageSize = 20;
  protected readonly total = signal(0);
  protected readonly unreadCount = this.api.unreadCount;
  protected readonly hasMore = computed(() => this.page() * this.pageSize < this.total());
  protected readonly eventLabel = notificationEventLabel;
  protected readonly notificationUrl = notificationResourceUrl;

  constructor() {
    this.loadNotifications();
  }

  loadMore(): void {
    if (!this.hasMore() || this.loading()) {
      return;
    }
    this.loadNotifications(this.page() + 1, true);
  }

  markAllRead(): void {
    if (this.unreadCount() === 0 || this.markingAll()) {
      return;
    }
    this.markingAll.set(true);
    this.error.set(null);
    this.success.set(null);
    this.api
      .markAllRead()
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.markingAll.set(false)),
      )
      .subscribe({
        next: () => {
          this.notifications.update((items) => items.map((item) => ({ ...item, is_read: true })));
          this.success.set('All notifications have been marked as read.');
        },
        error: () => this.error.set('Notifications could not be updated. Please try again.'),
      });
  }

  markRead(notification: Notification): void {
    if (notification.is_read || this.markingID() !== null) {
      return;
    }
    this.markingID.set(notification.id);
    this.error.set(null);
    this.success.set(null);
    this.api
      .markRead(notification.id)
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.markingID.set(null)),
      )
      .subscribe({
        next: (updated) => {
          this.updateNotification(updated);
          this.success.set('Notification marked as read.');
        },
        error: () => this.error.set('Notification could not be updated. Please try again.'),
      });
  }

  openNotification(event: MouseEvent, notification: Notification): void {
    event.preventDefault();
    const url = this.notificationUrl(notification);
    if (notification.is_read) {
      void this.router.navigateByUrl(url);
      return;
    }
    this.api
      .markRead(notification.id)
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: (updated) => {
          this.updateNotification(updated);
          void this.router.navigateByUrl(url);
        },
        error: () => {
          this.error.set('Notification could not be marked as read. Opening the related item anyway.');
          void this.router.navigateByUrl(url);
        },
      });
  }

  private loadNotifications(page = 1, append = false): void {
    this.loading.set(true);
    this.error.set(null);
    this.api
      .listNotifications(page, this.pageSize, append)
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.loading.set(false)),
      )
      .subscribe({
        next: (response) => {
          this.page.set(response.page);
          this.total.set(response.total);
          this.notifications.update((items) =>
            append ? [...items, ...response.notifications] : response.notifications,
          );
        },
        error: () => this.error.set('Notifications could not be loaded. Please try again.'),
      });
  }

  private updateNotification(updated: Notification): void {
    this.notifications.update((items) => items.map((item) => (item.id === updated.id ? updated : item)));
  }
}
