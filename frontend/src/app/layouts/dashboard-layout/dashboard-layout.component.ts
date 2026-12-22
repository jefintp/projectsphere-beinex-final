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
  roles: readonly UserRole[];
  exact?: boolean;
}

const navigation: readonly NavigationItem[] = [
  {
    label: 'Dashboard',
    path: '/dashboard',
    roles: ['SUPER_ADMIN', 'ORGANIZATION_ADMIN', 'PROJECT_MANAGER', 'TEAM_MEMBER'],
  },
  { label: 'Projects', path: '/projects', roles: ['ORGANIZATION_ADMIN', 'PROJECT_MANAGER', 'TEAM_MEMBER'] },
  { label: 'Tasks', path: '/tasks', roles: ['ORGANIZATION_ADMIN', 'PROJECT_MANAGER', 'TEAM_MEMBER'] },
  { label: 'Organization', path: '/organization', roles: ['ORGANIZATION_ADMIN'] },
  { label: 'Users', path: '/users', roles: ['ORGANIZATION_ADMIN'] },
  { label: 'Notifications', path: '/notifications', roles: ['ORGANIZATION_ADMIN', 'PROJECT_MANAGER', 'TEAM_MEMBER'] },
  {
    label: 'Change password',
    path: '/account/password',
    roles: ['SUPER_ADMIN', 'ORGANIZATION_ADMIN', 'PROJECT_MANAGER', 'TEAM_MEMBER'],
  },
  { label: 'Platform admin', path: '/admin', roles: ['SUPER_ADMIN'], exact: true },
  { label: 'Platform audit log', path: '/admin/audit-logs', roles: ['SUPER_ADMIN'], exact: true },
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
