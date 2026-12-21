import { ChangeDetectionStrategy, Component, computed, DestroyRef, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { Router, RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { AuthService } from '../../core/auth/auth.service';
import type { UserRole } from '../../core/auth/auth.models';
import { ButtonComponent } from '../../shared/components/atoms/button/button.component';

interface NavigationItem {
  label: string;
  path: string;
  roles: readonly UserRole[];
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
  { label: 'Platform admin', path: '/admin', roles: ['SUPER_ADMIN'] },
];

@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [ButtonComponent, RouterLink, RouterLinkActive, RouterOutlet],
  selector: 'app-dashboard-layout',
  styleUrl: './dashboard-layout.component.scss',
  templateUrl: './dashboard-layout.component.html',
})
export class DashboardLayoutComponent {
  protected readonly auth = inject(AuthService);
  protected readonly navigationOpen = signal(false);
  protected readonly logoutError = signal<string | null>(null);
  protected readonly navigationItems = computed(() => {
    const role = this.auth.currentUser()?.role;
    return role ? navigation.filter((item) => item.roles.includes(role)) : [];
  });
  protected readonly roleLabel = computed(() => this.auth.currentUser()?.role.replaceAll('_', ' ').toLowerCase() ?? '');

  private readonly destroyRef = inject(DestroyRef);
  private readonly router = inject(Router);

  toggleNavigation(): void {
    this.navigationOpen.update((open) => !open);
  }

  closeNavigation(): void {
    this.navigationOpen.set(false);
  }

  logout(): void {
    this.logoutError.set(null);
    this.auth
      .logout()
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: () => void this.router.navigateByUrl('/login'),
        error: () => this.logoutError.set('Could not end your session. Please try again.'),
      });
  }
}
