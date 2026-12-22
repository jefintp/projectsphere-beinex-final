import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { API_BASE_URL } from '../../../../core/api/api-base-url';
import { authInterceptor } from '../../../../core/interceptors/auth.interceptor';
import { DashboardPageComponent } from './dashboard-page.component';

describe('DashboardPageComponent', () => {
  let http: HttpTestingController;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [DashboardPageComponent],
      providers: [
        provideHttpClient(withInterceptors([authInterceptor])),
        provideHttpClientTesting(),
        provideRouter([]),
        { provide: API_BASE_URL, useValue: 'http://localhost:8080' },
      ],
    }).compileComponents();
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('loads team metrics and upcoming deadlines from the role-specific API response', () => {
    const fixture = TestBed.createComponent(DashboardPageComponent);
    fixture.detectChanges();

    const request = http.expectOne('http://localhost:8080/api/v1/dashboard');
    expect(request.request.method).toBe('GET');
    request.flush({
      role: 'TEAM_MEMBER',
      team_member: {
        assigned_tasks: 3,
        in_progress_tasks: 1,
        completed_tasks: 1,
        overdue_tasks: 0,
        upcoming_deadline_count: 1,
        upcoming_deadlines: [
          {
            id: 'task-1',
            title: 'Review onboarding',
            project: 'Website refresh',
            due_date: '2026-04-25',
          },
        ],
      },
    });
    fixture.detectChanges();

    expect(fixture.nativeElement.textContent).toContain('Team member overview');
    expect(fixture.nativeElement.textContent).toContain('My assigned tasks');
    expect(fixture.nativeElement.textContent).toContain('Review onboarding');
    expect(fixture.nativeElement.textContent).toContain('Website refresh');
    expect(fixture.nativeElement.textContent).not.toContain('Organization overview');
  });

  it('renders platform-only metrics for Super Admin and does not display tenant dashboards', () => {
    const fixture = TestBed.createComponent(DashboardPageComponent);
    fixture.detectChanges();

    http.expectOne('http://localhost:8080/api/v1/dashboard').flush({
      role: 'SUPER_ADMIN',
      super_admin: {
        total_organizations: 4,
        active_organizations: 3,
        inactive_organizations: 1,
      },
    });
    fixture.detectChanges();

    expect(fixture.nativeElement.textContent).toContain('Total organizations');
    expect(fixture.nativeElement.textContent).toContain('Manage organizations');
    expect(fixture.nativeElement.textContent).not.toContain('Total users');
    expect(fixture.nativeElement.textContent).not.toContain('My assigned tasks');
  });

  it('shows an error state and retries the dashboard request', () => {
    const fixture = TestBed.createComponent(DashboardPageComponent);
    fixture.detectChanges();

    http
      .expectOne('http://localhost:8080/api/v1/dashboard')
      .flush(
        { error: { code: 'internal_error', message: 'Unavailable' } },
        { status: 500, statusText: 'Server Error' },
      );
    fixture.detectChanges();
    expect(fixture.nativeElement.textContent).toContain('temporarily unavailable');

    (fixture.nativeElement.querySelector('button') as HTMLButtonElement).click();
    fixture.detectChanges();
    http.expectOne('http://localhost:8080/api/v1/dashboard').flush({
      role: 'ORGANIZATION_ADMIN',
      organization_admin: {
        total_users: 1,
        total_projects: 0,
        total_tasks: 0,
        completed_tasks: 0,
        in_progress_tasks: 0,
        pending_tasks: 0,
        overdue_tasks: 0,
        recent_activity: [],
      },
    });
    fixture.detectChanges();

    expect(fixture.nativeElement.textContent).toContain('No recent activity has been recorded yet.');
    expect(fixture.nativeElement.textContent).toContain('Tasks in progress');
    expect(fixture.nativeElement.textContent).toContain('Overdue tasks');
  });
});
