import { ChangeDetectionStrategy, Component, computed, DestroyRef, inject, signal } from '@angular/core';
import { HttpErrorResponse } from '@angular/common/http';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { Router, RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { AuthService } from '../../core/auth/auth.service';
import { AuthProfileService } from '../../core/auth/auth-profile.service';
import type { UserRole } from '../../core/auth/auth.models';
import { NotificationBellComponent } from '../../features/notifications/components/notification-bell/notification-bell.component';
import { ButtonComponent } from '../../shared/components/atoms/button/button.component';
import { getApiErrorMessage } from '../../shared/utils/api-error-message';

interface NavigationItem {
  label: string;
  path: string;
  icon: string;
  roles: readonly UserRole[];
  exact?: boolean;
}

const navigation: readonly NavigationItem[] = [
  {
    label: 'Dashboard',
    path: '/dashboard',
    icon: 'M3 10.5 10 4l7 6.5V17a1 1 0 0 1-1 1h-4v-5H8v5H4a1 1 0 0 1-1-1z',
    roles: ['SUPER_ADMIN', 'ORGANIZATION_ADMIN', 'PROJECT_MANAGER', 'TEAM_MEMBER'],
  },
  {
    label: 'Projects',
    path: '/projects',
    icon: 'M3 5.5A1.5 1.5 0 0 1 4.5 4h4L10 5.5h5.5A1.5 1.5 0 0 1 17 7v8.5a1.5 1.5 0 0 1-1.5 1.5h-11A1.5 1.5 0 0 1 3 15.5z',
    roles: ['ORGANIZATION_ADMIN', 'PROJECT_MANAGER', 'TEAM_MEMBER'],
  },
  {
    label: 'Tasks',
    path: '/tasks',
    icon: 'M5 4h10a1 1 0 0 1 1 1v11a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V5a1 1 0 0 1 1-1zm2 3h6M7 10h6m-6 3h4',
    roles: ['ORGANIZATION_ADMIN', 'PROJECT_MANAGER', 'TEAM_MEMBER'],
  },
  {
    label: 'Organization',
    path: '/organization',
    icon: 'M4 17V6l6-3 6 3v11M2.5 17h15M7 8h1m4 0h1m-6 3h1m4 0h1m-4 6v-3h2v3',
    roles: ['ORGANIZATION_ADMIN'],
  },
  {
    label: 'Organization Logs',
    path: '/organization/logs',
    icon: 'M10 3a7 7 0 1 0 7 7M10 6v4l2.5 1.5M13 3h4v4',
    roles: ['ORGANIZATION_ADMIN'],
    exact: true,
  },
  {
    label: 'Users',
    path: '/users',
    icon: 'M8 10a3 3 0 1 0 0-6 3 3 0 0 0 0 6zm5 7v-1a5 5 0 0 0-10 0v1m11-7a2.5 2.5 0 1 0 0-5m1 8a4 4 0 0 1 2 3.5V17',
    roles: ['ORGANIZATION_ADMIN'],
  },
  {
    label: 'Notifications',
    path: '/notifications',
    icon: 'M15 8a5 5 0 0 0-10 0c0 6-2 6-2 7h14c0-1-2-1-2-7m-7 10h4',
    roles: ['ORGANIZATION_ADMIN', 'PROJECT_MANAGER', 'TEAM_MEMBER'],
  },
  {
    label: 'Change password',
    path: '/account/password',
    icon: 'M6 9V6a4 4 0 0 1 8 0v3m-9 0h10a1 1 0 0 1 1 1v6a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1v-6a1 1 0 0 1 1-1zm5 4v2',
    roles: ['SUPER_ADMIN', 'ORGANIZATION_ADMIN', 'PROJECT_MANAGER', 'TEAM_MEMBER'],
  },
  {
    label: 'Platform admin',
    path: '/admin',
    icon: 'M3 5h14v10H3zm3 3h8m-8 4h5m-4 6h6',
    roles: ['SUPER_ADMIN'],
    exact: true,
  },
  {
    label: 'Platform audit log',
    path: '/admin/audit-logs',
    icon: 'M10 3a7 7 0 1 0 7 7M10 6v4l2.5 1.5M13 3h4v4',
    roles: ['SUPER_ADMIN'],
    exact: true,
  },
];

@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [ButtonComponent, NotificationBellComponent, RouterLink, RouterLinkActive, RouterOutlet],
  selector: 'app-dashboard-layout',
  styleUrl: './dashboard-layout.component.scss',
  templateUrl: './dashboard-layout.component.html',
})
export class DashboardLayoutComponent {
  private readonly destroyRef = inject(DestroyRef);
  private readonly router = inject(Router);
  private readonly profileService = inject(AuthProfileService);

  protected readonly auth = inject(AuthService);
  protected readonly navigationOpen = signal(false);
  protected readonly profileError = signal<string | null>(null);
  protected readonly navigationItems = computed(() => {
    const role = this.auth.currentUser()?.role;
    return role ? navigation.filter((item) => item.roles.includes(role)) : [];
  });
  protected readonly roleLabel = computed(() => this.auth.currentUser()?.role.replaceAll('_', ' ').toLowerCase() ?? '');
  protected readonly hasTenantNotifications = computed(() => {
    const role = this.auth.currentUser()?.role;
    return role !== undefined && role !== 'SUPER_ADMIN';
  });

  constructor() {
    this.profileService
      .getCurrentProfile()
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        error: (error: unknown) => {
          if (!(error instanceof HttpErrorResponse && error.status === 401)) {
            this.profileError.set(getApiErrorMessage(error));
          }
        },
      });
  }

  toggleNavigation(): void {
    this.navigationOpen.update((open) => !open);
  }

  closeNavigation(): void {
    this.navigationOpen.set(false);
  }

  logout(): void {
    this.auth
      .logout()
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: () => void this.router.navigateByUrl('/login'),
        error: () => void this.router.navigateByUrl('/login?logout=failed', { replaceUrl: true }),
      });
  }
}
