import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import type { AuthenticatedUser } from '../../../../core/auth/auth.models';
import { API_BASE_URL } from '../../../../core/api/api-base-url';
import { AuthService } from '../../../../core/auth/auth.service';
import { TasksPageComponent } from './tasks-page.component';

describe('TasksPageComponent', () => {
  let http: HttpTestingController;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [TasksPageComponent],
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        provideRouter([]),
        { provide: API_BASE_URL, useValue: 'http://localhost:8080' },
        {
          provide: AuthService,
          useValue: {
            currentUser: signal<AuthenticatedUser | null>({
              id: 'member-1',
              name: 'Team Member',
              email: 'member@example.com',
              role: 'TEAM_MEMBER',
            }),
          },
        },
      ],
    }).compileComponents();
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('shows assigned work and applies search and due-date filters without exposing manager controls', () => {
    const fixture = TestBed.createComponent(TasksPageComponent);
    fixture.detectChanges();

    const projectRequest = http.expectOne((request) => request.url === 'http://localhost:8080/api/v1/projects');
    expect(projectRequest.request.params.has('tenant_id')).toBe(false);
    projectRequest.flush({
      projects: [
        {
          id: 'project-1',
          tenant_id: 'tenant-1',
          name: 'Website refresh',
          description: '',
          status: 'ACTIVE',
          created_at: '2026-07-01T10:00:00Z',
          updated_at: '2026-07-01T10:00:00Z',
        },
      ],
      page: 1,
      page_size: 100,
      total: 1,
    });

    const taskRequest = http.expectOne((request) => request.url === 'http://localhost:8080/api/v1/tasks');
    expect(taskRequest.request.params.has('tenant_id')).toBe(false);
    taskRequest.flush({
      tasks: [
        {
          id: 'task-1',
          tenant_id: 'tenant-1',
          project_id: 'project-1',
          title: 'Review onboarding',
          description: 'Check the flow.',
          status: 'IN_PROGRESS',
          priority: 'HIGH',
          due_date: '2026-07-20',
          assigned_user_id: 'member-1',
          assigned_user: { id: 'member-1', name: 'Team Member', email: 'member@example.com' },
          created_at: '2026-07-01T10:00:00Z',
          updated_at: '2026-07-02T10:00:00Z',
        },
      ],
      page: 1,
      page_size: 10,
      total: 1,
    });
    fixture.detectChanges();

    expect(fixture.nativeElement.textContent).toContain('Review onboarding');
    expect(fixture.nativeElement.textContent).toContain('Website refresh');
    expect(fixture.nativeElement.textContent).not.toContain('Create task');
    const filterLabels = Array.from(
      fixture.nativeElement.querySelectorAll('.filter-panel label') as NodeListOf<HTMLLabelElement>,
    ).map((label) => label.textContent?.trim());
    expect(filterLabels).not.toContain('Assignee');

    const search = fixture.nativeElement.querySelector('input[type="search"]') as HTMLInputElement;
    search.value = 'onboarding';
    search.dispatchEvent(new Event('input'));
    const dueDates = fixture.nativeElement.querySelectorAll('input[type="date"]') as NodeListOf<HTMLInputElement>;
    dueDates[0].value = '2026-07-01';
    dueDates[0].dispatchEvent(new Event('input'));
    dueDates[1].value = '2026-07-31';
    dueDates[1].dispatchEvent(new Event('input'));
    fixture.detectChanges();

    (fixture.nativeElement.querySelector('.apply-button') as HTMLButtonElement).click();
    fixture.detectChanges();
    const filteredRequest = http.expectOne(
      (request) =>
        request.url === 'http://localhost:8080/api/v1/tasks' &&
        request.params.get('q') === 'onboarding' &&
        request.params.get('due_after') === '2026-07-01' &&
        request.params.get('due_before') === '2026-07-31',
    );
    filteredRequest.flush({ tasks: [], page: 1, page_size: 10, total: 0 });
    fixture.detectChanges();
    expect(fixture.nativeElement.textContent).toContain('No tasks found');
  });

  it('constrains due-date calendars and rejects an inverted due-date range', () => {
    const fixture = TestBed.createComponent(TasksPageComponent);
    fixture.detectChanges();

    http
      .expectOne((request) => request.url === 'http://localhost:8080/api/v1/projects')
      .flush({
        projects: [],
        page: 1,
        page_size: 100,
        total: 0,
      });
    http
      .expectOne((request) => request.url === 'http://localhost:8080/api/v1/tasks')
      .flush({
        tasks: [],
        page: 1,
        page_size: 10,
        total: 0,
      });

    const [dueAfter, dueBefore] = fixture.nativeElement.querySelectorAll(
      'input[type="date"]',
    ) as NodeListOf<HTMLInputElement>;
    dueAfter.value = '2026-07-15';
    dueAfter.dispatchEvent(new Event('input'));
    dueBefore.value = '2026-07-15';
    dueBefore.dispatchEvent(new Event('input'));
    fixture.detectChanges();

    expect(dueAfter.getAttribute('max')).toBe('2026-07-15');
    expect(dueBefore.getAttribute('min')).toBe('2026-07-15');
    (fixture.nativeElement.querySelector('.apply-button') as HTMLButtonElement).click();
    http
      .expectOne(
        (request) =>
          request.url === 'http://localhost:8080/api/v1/tasks' &&
          request.params.get('due_after') === '2026-07-15' &&
          request.params.get('due_before') === '2026-07-15',
      )
      .flush({ tasks: [], page: 1, page_size: 10, total: 0 });

    dueAfter.value = '2026-07-16';
    dueAfter.dispatchEvent(new Event('input'));
    fixture.detectChanges();
    expect(dueAfter.getAttribute('max')).toBe('2026-07-15');
    expect(dueBefore.getAttribute('min')).toBe('2026-07-16');

    (fixture.nativeElement.querySelector('.apply-button') as HTMLButtonElement).click();
    fixture.detectChanges();
    expect(fixture.nativeElement.textContent).toContain(
      'The “due on or after” date must not be after the “due on or before” date.',
    );
    http.expectNone((request) => request.url === 'http://localhost:8080/api/v1/tasks');
  });
});
