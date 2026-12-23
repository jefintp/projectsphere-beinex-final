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

    expect(fixture.nativeElement.textContent).toContain('Overview');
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

  it('retries the request and renders organization metrics, access, work, and activity', () => {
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
        total_users: 3,
        organization_admins: 1,
        project_managers: 1,
        team_members: 1,
        total_projects: 2,
        total_tasks: 8,
        completed_tasks: 4,
        in_progress_tasks: 2,
        pending_tasks: 1,
        overdue_tasks: 1,
        recent_activity: [
          {
            action: 'project updated',
            entity_type: 'PROJECT',
            actor_name: 'Alex Morgan',
            occurred_at: '2026-03-01T10:00:00Z',
          },
        ],
      },
    });
    fixture.detectChanges();

    expect(fixture.nativeElement.textContent).toContain('Total users');
    expect(fixture.nativeElement.textContent).toContain('Total projects');
    expect(fixture.nativeElement.textContent).toContain('Total tasks');
    expect(fixture.nativeElement.textContent).toContain('Overdue tasks');
    expect(fixture.nativeElement.textContent).toContain('People and access');
    expect(fixture.nativeElement.textContent).toContain('Organization admins');
    expect(fixture.nativeElement.textContent).toContain('Project managers');
    expect(fixture.nativeElement.textContent).toContain('Team members');
    expect(fixture.nativeElement.textContent).not.toContain('Other members');
    expect(fixture.nativeElement.textContent).toContain('Work across the organization');
    expect(fixture.nativeElement.textContent).toContain('Tasks in progress');
    expect(fixture.nativeElement.textContent).toContain('Recent organization activity');
    expect(fixture.nativeElement.textContent).toContain('Project Updated');
    expect(fixture.nativeElement.textContent).toContain('Alex Morgan');
    expect(fixture.nativeElement.textContent).toContain('Manage users');
    expect(fixture.nativeElement.textContent).toContain('View all logs');
    expect(fixture.nativeElement.textContent).not.toContain('AUDIT HISTORY');
    expect(fixture.nativeElement.textContent).not.toContain('Add user');
    expect(fixture.nativeElement.textContent).not.toContain('Invite user');
    const statCards = Array.from(
      fixture.nativeElement.querySelectorAll('.organization-admin-dashboard .stats-grid .stat-card'),
    ) as HTMLElement[];
    expect(
      statCards.map((card) => [
        card.querySelector('h2')?.textContent?.trim(),
        card.querySelector('.stat-value')?.textContent?.trim(),
      ]),
    ).toEqual([
      ['Total users', '3'],
      ['Total projects', '2'],
      ['Total tasks', '8'],
      ['Overdue tasks', '1'],
    ]);
    const peoplePanel = fixture.nativeElement.querySelector('[aria-labelledby="people-heading"]') as HTMLElement;
    expect(
      Array.from(peoplePanel.querySelectorAll('li')).map((row) =>
        Array.from(row.querySelectorAll('strong')).map((value) => value.textContent?.trim()),
      ),
    ).toEqual([
      ['Organization admins', '1'],
      ['Project managers', '1'],
      ['Team members', '1'],
    ]);
    const workPanel = fixture.nativeElement.querySelector('[aria-labelledby="work-heading"]') as HTMLElement;
    expect(
      Array.from(workPanel.querySelectorAll('li')).map((row) =>
        Array.from(row.querySelectorAll('strong')).map((value) => value.textContent?.trim()),
      ),
    ).toEqual([
      ['Completed tasks', '4'],
      ['Tasks in progress', '2'],
      ['Pending tasks', '1'],
    ]);
    const logsLink = fixture.nativeElement.querySelector('a[href="/organization/logs"]') as HTMLAnchorElement | null;
    expect(logsLink?.textContent).toContain('View all logs');
  });

  it('shows an empty state when organization activity is unavailable', () => {
    const fixture = TestBed.createComponent(DashboardPageComponent);
    fixture.detectChanges();
    http.expectOne('http://localhost:8080/api/v1/dashboard').flush({
      role: 'ORGANIZATION_ADMIN',
      organization_admin: {
        total_users: 1,
        organization_admins: 1,
        project_managers: 0,
        team_members: 0,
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

    expect(fixture.nativeElement.textContent).toContain('No activity to show yet');
    expect(fixture.nativeElement.textContent).toContain('View all logs');
  });
});
