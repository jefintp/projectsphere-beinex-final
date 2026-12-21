import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { API_BASE_URL } from '../../../core/api/api-base-url';
import { TaskCommentsApiService } from './task-comments-api.service';

describe('TaskCommentsApiService', () => {
  let api: TaskCommentsApiService;
  let http: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        { provide: API_BASE_URL, useValue: 'http://localhost:8080' },
      ],
    });
    api = TestBed.inject(TaskCommentsApiService);
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('lists comments through the task-scoped endpoint', () => {
    api.listComments('task-1').subscribe();
    const request = http.expectOne('http://localhost:8080/api/v1/tasks/task-1/comments');
    expect(request.request.method).toBe('GET');
    request.flush({ comments: [] });
  });

  it('posts only comment content without client-supplied author or tenant data', () => {
    api.createComment('task-1', { content: 'Review complete.' }).subscribe();
    const request = http.expectOne('http://localhost:8080/api/v1/tasks/task-1/comments');
    expect(request.request.method).toBe('POST');
    expect(request.request.body).toEqual({ content: 'Review complete.' });
    expect(request.request.body).not.toHaveProperty('author_id');
    expect(request.request.body).not.toHaveProperty('tenant_id');
    request.flush({
      comment: {
        id: 'comment-1',
        task_id: 'task-1',
        content: 'Review complete.',
        author: { id: 'user-1', name: 'Alex Morgan', email: 'alex@example.com' },
        created_at: '2026-07-01T10:00:00Z',
      },
    });
  });
});
