import { DatePipe } from '@angular/common';
import { ChangeDetectionStrategy, Component, DestroyRef, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { Router, RouterLink } from '@angular/router';
import { catchError, EMPTY, finalize, switchMap, timer } from 'rxjs';
import { NotificationsApiService } from '../../data/notifications-api.service';
import type { Notification } from '../../models/notification.models';
import { notificationEventLabel, notificationResourceUrl } from '../../utils/notification-view.utils';

@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [DatePipe, RouterLink],
  selector: 'app-notification-bell',
  styleUrl: './notification-bell.component.scss',
  templateUrl: './notification-bell.component.html',
})
export class NotificationBellComponent {
  private readonly api = inject(NotificationsApiService);
  private readonly destroyRef = inject(DestroyRef);
  private readonly router = inject(Router);

  protected readonly isOpen = signal(false);
  protected readonly notifications = signal<Notification[]>([]);
  protected readonly loading = signal(false);
  protected readonly markingAll = signal(false);
  protected readonly error = signal<string | null>(null);
  protected readonly unreadCount = this.api.unreadCount;
  protected readonly eventLabel = notificationEventLabel;
  protected readonly notificationUrl = notificationResourceUrl;

  constructor() {
    timer(0, 60_000)
      .pipe(
        switchMap(() => {
          this.loading.set(true);
          return this.api.listNotifications(1, 5).pipe(
            finalize(() => this.loading.set(false)),
            catchError(() => {
              this.error.set('Notifications could not be loaded. Please try again.');
              return EMPTY;
            }),
          );
        }),
        takeUntilDestroyed(this.destroyRef),
      )
      .subscribe({
        next: (response) => this.notifications.set(response.notifications),
      });
  }

  toggle(): void {
    const open = !this.isOpen();
    this.isOpen.set(open);
    this.error.set(null);
    if (open) {
      this.loadNotifications();
    }
  }

  close(): void {
    this.isOpen.set(false);
  }

  markAllRead(): void {
    if (this.markingAll() || this.unreadCount() === 0) {
      return;
    }
    this.markingAll.set(true);
    this.error.set(null);
    this.api
      .markAllRead()
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.markingAll.set(false)),
      )
      .subscribe({
        next: () => this.notifications.update((items) => items.map((item) => ({ ...item, is_read: true }))),
        error: () => this.error.set('Notifications could not be updated. Please try again.'),
      });
  }

  openNotification(event: MouseEvent, notification: Notification): void {
    event.preventDefault();
    const url = notificationResourceUrl(notification);
    if (notification.is_read) {
      this.close();
      void this.router.navigateByUrl(url);
      return;
    }
    this.api
      .markRead(notification.id)
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: (updated) => {
          this.notifications.update((items) => items.map((item) => (item.id === updated.id ? updated : item)));
          this.close();
          void this.router.navigateByUrl(url);
        },
        error: () => this.error.set('Notification could not be marked as read. Please try again.'),
      });
  }

  private loadNotifications(): void {
    this.loading.set(true);
    this.api
      .listNotifications(1, 5)
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.loading.set(false)),
      )
      .subscribe({
        next: (response) => this.notifications.set(response.notifications),
        error: () => this.error.set('Notifications could not be loaded. Please try again.'),
      });
  }
}
