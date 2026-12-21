import { Component } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { RouterTestingHarness } from '@angular/router/testing';
import { beforeEach, describe, expect, it } from 'vitest';
import { AuthService } from '../auth/auth.service';
import type { AuthenticatedUser } from '../auth/auth.models';
import { authGuard, roleGuard } from './auth.guard';

@Component({ selector: 'app-test-login-route', standalone: true, template: '<p>Sign in</p>' })
class LoginRouteComponent {}

@Component({ selector: 'app-test-protected-route', standalone: true, template: '<p>Protected content</p>' })
class ProtectedRouteComponent {}

@Component({ selector: 'app-test-dashboard-route', standalone: true, template: '<p>Dashboard</p>' })
class DashboardRouteComponent {}

@Component({ selector: 'app-test-organization-route', standalone: true, template: '<p>Organization settings</p>' })
class OrganizationRouteComponent {}

describe('authentication route guards', () => {
  let authenticated: boolean;
  let currentUser: AuthenticatedUser | null;

  const authStub = {
    isAuthenticated: () => authenticated,
    currentUser: () => currentUser,
  };

  beforeEach(async () => {
    authenticated = false;
    currentUser = null;
    await TestBed.configureTestingModule({
      imports: [LoginRouteComponent, ProtectedRouteComponent, DashboardRouteComponent, OrganizationRouteComponent],
      providers: [
        provideRouter([
          { path: 'login', component: LoginRouteComponent },
          { path: 'dashboard', component: DashboardRouteComponent },
          { path: 'private', canActivate: [authGuard], component: ProtectedRouteComponent },
          {
            path: 'organization',
            canActivate: [roleGuard],
            data: { roles: ['ORGANIZATION_ADMIN'] },
            component: OrganizationRouteComponent,
          },
        ]),
        { provide: AuthService, useValue: authStub },
      ],
    }).compileComponents();
  });

  it('redirects an unauthenticated visitor away from a protected route', async () => {
    const harness = await RouterTestingHarness.create();

    await harness.navigateByUrl('/private');

    expect(harness.routeNativeElement?.textContent).toContain('Sign in');
  });

  it('redirects an authenticated user to the dashboard when their role is not permitted', async () => {
    authenticated = true;
    currentUser = {
      id: 'member-id',
      name: 'Team Member',
      email: 'member@example.com',
      role: 'TEAM_MEMBER',
    };
    const harness = await RouterTestingHarness.create();

    await harness.navigateByUrl('/organization');

    expect(harness.routeNativeElement?.textContent).toContain('Dashboard');
  });
});
