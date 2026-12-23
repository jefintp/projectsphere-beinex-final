import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { of } from 'rxjs';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { AuthenticatedUser } from '../../core/auth/auth.models';
import { AuthProfileService } from '../../core/auth/auth-profile.service';
import { AuthService } from '../../core/auth/auth.service';
import { NotificationsApiService } from '../../features/notifications/data/notifications-api.service';
import { DashboardLayoutComponent } from './dashboard-layout.component';

describe('DashboardLayoutComponent', () => {
  afterEach(() => TestBed.resetTestingModule());

  it('shows platform administration and audit navigation only to Super Admin', async () => {
    await TestBed.configureTestingModule({
      imports: [DashboardLayoutComponent],
      providers: [
        provideRouter([]),
        {
          provide: AuthService,
          useValue: {
            currentUser: signal<AuthenticatedUser | null>({
              id: 'admin-1',
              name: 'Platform Admin',
              email: 'admin@example.com',
              role: 'SUPER_ADMIN',
            }),
            logout: vi.fn(),
          },
        },
        { provide: AuthProfileService, useValue: { getCurrentProfile: () => of({ user: null }) } },
      ],
    }).compileComponents();

    const fixture = TestBed.createComponent(DashboardLayoutComponent);
    fixture.detectChanges();

    const links = fixture.nativeElement.querySelectorAll('.sidebar a') as NodeListOf<HTMLAnchorElement>;
    const navigationLinks = Array.from(links, (link) => link.textContent?.trim());
    expect(navigationLinks).toContain('Platform admin');
    expect(navigationLinks).toContain('Platform audit log');
    expect(navigationLinks).not.toContain('Projects');
  });

  it('shows organization logs only to Organization Admin', async () => {
    await TestBed.configureTestingModule({
      imports: [DashboardLayoutComponent],
      providers: [
        provideRouter([]),
        {
          provide: AuthService,
          useValue: {
            currentUser: signal<AuthenticatedUser | null>({
              id: 'org-admin-1',
              name: 'Organization Admin',
              email: 'admin@example.com',
              role: 'ORGANIZATION_ADMIN',
              tenant_id: 'tenant-1',
            }),
            logout: vi.fn(),
          },
        },
        { provide: AuthProfileService, useValue: { getCurrentProfile: () => of({ user: null }) } },
        {
          provide: NotificationsApiService,
          useValue: {
            unreadCount: signal(0),
            listNotifications: () => of({ notifications: [], page: 1, page_size: 5, total: 0 }),
          },
        },
      ],
    }).compileComponents();

    const fixture = TestBed.createComponent(DashboardLayoutComponent);
    fixture.detectChanges();

    const links = fixture.nativeElement.querySelectorAll('.sidebar a') as NodeListOf<HTMLAnchorElement>;
    const navigationLinks = Array.from(links, (link) => link.textContent?.trim());
    expect(navigationLinks).toContain('Organization Logs');
    expect(navigationLinks).not.toContain('Platform audit log');
    expect(navigationLinks).not.toContain('Platform admin');
  });
});
