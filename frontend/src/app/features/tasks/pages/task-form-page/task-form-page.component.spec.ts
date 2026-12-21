import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { Component } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { ActivatedRoute, provideRouter } from '@angular/router';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { API_BASE_URL } from '../../../../core/api/api-base-url';
import { TaskFormPageComponent } from './task-form-page.component';

@Component({
  selector: 'app-task-route-stub',
  standalone: true,
  template: '',
})
class TaskRouteStubComponent {}

describe('TaskFormPageComponent', () => {
  let http: HttpTestingController;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [TaskFormPageComponent],
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        provideRouter([{ path: 'tasks/:taskId', component: TaskRouteStubComponent }]),
        { provide: API_BASE_URL, useValue: 'http://localhost:8080' },
        {
          provide: ActivatedRoute,
          useValue: {
            snapshot: {
              paramMap: { get: () => null },
            },
          },
        },
      ],
    }).compileComponents();
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('creates a task using a project and an active project member selected from API data', () => {
    const fixture = TestBed.createComponent(TaskFormPageComponent);
    fixture.detectChanges();

    http
      .expectOne((request) => request.url === 'http://localhost:8080/api/v1/projects')
      .flush({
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
    fixture.detectChanges();

    const projectSelect = fixture.nativeElement.querySelector('[formControlName="project_id"]') as HTMLSelectElement;
    projectSelect.value = 'project-1';
    projectSelect.dispatchEvent(new Event('change'));
    fixture.detectChanges();

    http
      .expectOne(
        (request) =>
          request.url === 'http://localhost:8080/api/v1/projects/project-1/members' &&
          request.params.get('page_size') === '100',
      )
      .flush({
        members: [
          {
            id: 'membership-1',
            user: { id: 'user-1', name: 'Alex Morgan', email: 'alex@example.com' },
            role_code: 'TEAM_MEMBER',
            status: 'ACTIVE',
            joined_at: '2026-07-01T10:00:00Z',
          },
        ],
        page: 1,
        page_size: 100,
        total: 1,
      });
    fixture.detectChanges();

    const title = fixture.nativeElement.querySelector('[formControlName="title"]') as HTMLInputElement;
    title.value = 'Review onboarding';
    title.dispatchEvent(new Event('input'));
    const dueDate = fixture.nativeElement.querySelector('[formControlName="due_date"]') as HTMLInputElement;
    dueDate.value = '2026-07-31';
    dueDate.dispatchEvent(new Event('input'));
    const assignee = fixture.nativeElement.querySelector('[formControlName="assigned_user_id"]') as HTMLSelectElement;
    assignee.value = 'user-1';
    assignee.dispatchEvent(new Event('change'));
    fixture.detectChanges();

    (fixture.nativeElement.querySelector('button[type="submit"]') as HTMLButtonElement).click();
    const createRequest = http.expectOne('http://localhost:8080/api/v1/tasks');
    expect(createRequest.request.method).toBe('POST');
    expect(createRequest.request.body).toEqual({
      project_id: 'project-1',
      title: 'Review onboarding',
      description: '',
      priority: 'MEDIUM',
      due_date: '2026-07-31',
      assigned_user_id: 'user-1',
    });
    createRequest.flush({
      task: {
        id: 'task-1',
        tenant_id: 'tenant-1',
        project_id: 'project-1',
        title: 'Review onboarding',
        description: '',
        status: 'TODO',
        priority: 'MEDIUM',
        due_date: '2026-07-31',
        assigned_user_id: 'user-1',
        created_at: '2026-07-01T10:00:00Z',
        updated_at: '2026-07-01T10:00:00Z',
      },
    });
  });
});
