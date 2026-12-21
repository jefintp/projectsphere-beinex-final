import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { API_BASE_URL } from '../../../core/api/api-base-url';
import { TaskApiService } from './task-api.service';

describe('TaskApiService', () => {
  let api: TaskApiService;
  let http: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        { provide: API_BASE_URL, useValue: 'http://localhost:8080' },
      ],
    });
    api = TestBed.inject(TaskApiService);
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('sends the task list filters, including due-date bounds, without client tenant context', () => {
    api
      .listTasks({
        q: 'review',
        project_id: 'project-1',
        status: 'IN_PROGRESS',
        priority: 'HIGH',
        assigned_user_id: 'user-1',
        due_after: '2026-07-01',
        due_before: '2026-07-31',
        sort_by: 'due_date',
        sort_order: 'asc',
        page: 2,
        page_size: 10,
      })
      .subscribe();

    const request = http.expectOne((req) => req.url === 'http://localhost:8080/api/v1/tasks');
    expect(request.request.method).toBe('GET');
    expect(request.request.params.get('q')).toBe('review');
    expect(request.request.params.get('project_id')).toBe('project-1');
    expect(request.request.params.get('status')).toBe('IN_PROGRESS');
    expect(request.request.params.get('priority')).toBe('HIGH');
    expect(request.request.params.get('assigned_user_id')).toBe('user-1');
    expect(request.request.params.get('due_after')).toBe('2026-07-01');
    expect(request.request.params.get('due_before')).toBe('2026-07-31');
    expect(request.request.params.get('sort_by')).toBe('due_date');
    expect(request.request.params.get('page')).toBe('2');
    expect(request.request.params.has('tenant_id')).toBe(false);
    request.flush({ tasks: [], page: 2, page_size: 10, total: 0 });
  });

  it('uses the implemented CRUD, assignment, and status endpoints and payloads', () => {
    const taskId = 'task-1';
    const task = {
      id: taskId,
      tenant_id: 'tenant-1',
      project_id: 'project-1',
      title: 'Review onboarding',
      description: '',
      status: 'TODO',
      priority: 'MEDIUM',
      created_at: '2026-07-01T10:00:00Z',
      updated_at: '2026-07-01T10:00:00Z',
    };

    api
      .createTask({ project_id: 'project-1', title: 'Review onboarding', description: '', priority: 'MEDIUM' })
      .subscribe();
    const createRequest = http.expectOne('http://localhost:8080/api/v1/tasks');
    expect(createRequest.request.method).toBe('POST');
    expect(createRequest.request.body).toEqual({
      project_id: 'project-1',
      title: 'Review onboarding',
      description: '',
      priority: 'MEDIUM',
    });
    createRequest.flush({ task });

    api.getTask(taskId).subscribe();
    const getRequest = http.expectOne(`http://localhost:8080/api/v1/tasks/${taskId}`);
    expect(getRequest.request.method).toBe('GET');
    getRequest.flush({ task });

    api
      .updateTask(taskId, { title: 'Review onboarding v2', description: 'Check the flow', priority: 'HIGH' })
      .subscribe();
    const updateRequest = http.expectOne(`http://localhost:8080/api/v1/tasks/${taskId}`);
    expect(updateRequest.request.method).toBe('PUT');
    expect(updateRequest.request.body).toEqual({
      title: 'Review onboarding v2',
      description: 'Check the flow',
      priority: 'HIGH',
    });
    updateRequest.flush({ task: { ...task, title: 'Review onboarding v2', priority: 'HIGH' } });

    api.assignTask(taskId, 'user-1').subscribe();
    const assignmentRequest = http.expectOne(`http://localhost:8080/api/v1/tasks/${taskId}/assignee`);
    expect(assignmentRequest.request.method).toBe('PATCH');
    expect(assignmentRequest.request.body).toEqual({ assigned_user_id: 'user-1' });
    assignmentRequest.flush({ task: { ...task, assigned_user_id: 'user-1' } });

    api.updateTaskStatus(taskId, { status: 'IN_PROGRESS' }).subscribe();
    const statusRequest = http.expectOne(`http://localhost:8080/api/v1/tasks/${taskId}/status`);
    expect(statusRequest.request.method).toBe('PATCH');
    expect(statusRequest.request.body).toEqual({ status: 'IN_PROGRESS' });
    statusRequest.flush({ task: { ...task, status: 'IN_PROGRESS' } });

    api.deleteTask(taskId).subscribe();
    const deleteRequest = http.expectOne(`http://localhost:8080/api/v1/tasks/${taskId}`);
    expect(deleteRequest.request.method).toBe('DELETE');
    deleteRequest.flush(null, { status: 204, statusText: 'No Content' });
  });
});
