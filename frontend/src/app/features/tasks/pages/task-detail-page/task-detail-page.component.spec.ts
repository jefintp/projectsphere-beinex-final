import { provideHttpClient } from '@angular/common/http';
import { HttpEventType } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { ActivatedRoute, provideRouter } from '@angular/router';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import type { AuthenticatedUser } from '../../../../core/auth/auth.models';
import { API_BASE_URL } from '../../../../core/api/api-base-url';
import { AuthService } from '../../../../core/auth/auth.service';
import { TaskDetailPageComponent } from './task-detail-page.component';

describe('TaskDetailPageComponent', () => {
  let http: HttpTestingController;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [TaskDetailPageComponent],
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        provideRouter([]),
        { provide: API_BASE_URL, useValue: 'http://localhost:8080' },
        {
          provide: ActivatedRoute,
          useValue: {
            snapshot: {
              paramMap: { get: () => 'task-1' },
              queryParamMap: { get: () => null },
            },
          },
        },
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

  it('limits a Team Member to a permitted next status and uses the backend status endpoint', () => {
    const fixture = TestBed.createComponent(TaskDetailPageComponent);
    fixture.detectChanges();

    http.expectOne('http://localhost:8080/api/v1/tasks/task-1').flush({
      task: {
        id: 'task-1',
        tenant_id: 'tenant-1',
        project_id: 'project-1',
        title: 'Review onboarding',
        description: 'Check the setup flow.',
        status: 'IN_PROGRESS',
        priority: 'HIGH',
        assigned_user_id: 'member-1',
        assigned_user: { id: 'member-1', name: 'Team Member', email: 'member@example.com' },
        created_at: '2026-07-01T10:00:00Z',
        updated_at: '2026-07-02T10:00:00Z',
      },
    });
    http.expectOne('http://localhost:8080/api/v1/projects/project-1').flush({
      project: {
        id: 'project-1',
        tenant_id: 'tenant-1',
        name: 'Website refresh',
        description: 'Refresh the site.',
        status: 'ACTIVE',
        created_at: '2026-07-01T10:00:00Z',
        updated_at: '2026-07-02T10:00:00Z',
      },
    });
    http
      .expectOne(
        (request) =>
          request.url === 'http://localhost:8080/api/v1/projects/project-1/members' &&
          request.params.get('page_size') === '100',
      )
      .flush({ members: [], page: 1, page_size: 100, total: 0 });
    http.expectOne('http://localhost:8080/api/v1/tasks/task-1/comments').flush({
      comments: [
        {
          id: 'comment-1',
          task_id: 'task-1',
          content: 'Initial review note.',
          author: { id: 'author-1', name: 'Alex Morgan', email: 'alex@example.com' },
          created_at: '2026-07-01T10:00:00Z',
        },
      ],
    });
    http.expectOne('http://localhost:8080/api/v1/tasks/task-1/attachments').flush({ attachments: [] });
    fixture.detectChanges();

    expect(fixture.nativeElement.textContent).toContain('Website refresh');
    expect(fixture.nativeElement.textContent).toContain('Initial review note.');
    expect(fixture.nativeElement.textContent).toContain('Alex Morgan');
    expect(fixture.nativeElement.querySelector('time[datetime="2026-07-01T10:00:00Z"]')).not.toBeNull();
    expect(fixture.nativeElement.textContent).not.toContain('Edit task');
    expect(fixture.nativeElement.textContent).not.toContain('Delete task');
    expect(fixture.nativeElement.textContent).not.toContain('Assign to a project member');

    const statusSelect = fixture.nativeElement.querySelector('.action-form select') as HTMLSelectElement;
    expect(Array.from(statusSelect.options).map((option) => option.value)).toEqual(['IN_PROGRESS', 'REVIEW']);
    statusSelect.value = 'REVIEW';
    statusSelect.dispatchEvent(new Event('change'));
    fixture.detectChanges();
    (fixture.nativeElement.querySelector('.action-form button[type="submit"]') as HTMLButtonElement).click();

    const statusRequest = http.expectOne('http://localhost:8080/api/v1/tasks/task-1/status');
    expect(statusRequest.request.method).toBe('PATCH');
    expect(statusRequest.request.body).toEqual({ status: 'REVIEW' });
    statusRequest.flush({
      task: {
        id: 'task-1',
        tenant_id: 'tenant-1',
        project_id: 'project-1',
        title: 'Review onboarding',
        description: 'Check the setup flow.',
        status: 'REVIEW',
        priority: 'HIGH',
        assigned_user_id: 'member-1',
        assigned_user: { id: 'member-1', name: 'Team Member', email: 'member@example.com' },
        created_at: '2026-07-01T10:00:00Z',
        updated_at: '2026-07-03T10:00:00Z',
      },
    });
    fixture.detectChanges();

    expect(fixture.nativeElement.textContent).toContain('Task status updated.');
    expect(fixture.nativeElement.textContent).toContain('review');

    const commentInput = fixture.nativeElement.querySelector('#comment-content') as HTMLTextAreaElement;
    commentInput.value = '  Follow-up complete.  ';
    commentInput.dispatchEvent(new Event('input'));
    fixture.detectChanges();
    (fixture.nativeElement.querySelector('.task-comment-form button[type="submit"]') as HTMLButtonElement).click();

    const createCommentRequest = http.expectOne('http://localhost:8080/api/v1/tasks/task-1/comments');
    expect(createCommentRequest.request.method).toBe('POST');
    expect(createCommentRequest.request.body).toEqual({ content: 'Follow-up complete.' });
    createCommentRequest.flush({
      comment: {
        id: 'comment-2',
        task_id: 'task-1',
        content: 'Follow-up complete.',
        author: { id: 'member-1', name: 'Team Member', email: 'member@example.com' },
        created_at: '2026-07-03T10:00:00Z',
      },
    });
    http.expectOne('http://localhost:8080/api/v1/tasks/task-1/comments').flush({
      comments: [
        {
          id: 'comment-1',
          task_id: 'task-1',
          content: 'Initial review note.',
          author: { id: 'author-1', name: 'Alex Morgan', email: 'alex@example.com' },
          created_at: '2026-07-01T10:00:00Z',
        },
        {
          id: 'comment-2',
          task_id: 'task-1',
          content: 'Follow-up complete.',
          author: { id: 'member-1', name: 'Team Member', email: 'member@example.com' },
          created_at: '2026-07-03T10:00:00Z',
        },
      ],
    });
    fixture.detectChanges();
    expect(fixture.nativeElement.textContent).toContain('Comment added.');
    expect(fixture.nativeElement.textContent).toContain('Follow-up complete.');
    expect(fixture.nativeElement.textContent).toContain('Team Member');
  });

  it('uploads task attachments with progress and refreshes the task file list', () => {
    const fixture = TestBed.createComponent(TaskDetailPageComponent);
    fixture.detectChanges();
    http.expectOne('http://localhost:8080/api/v1/tasks/task-1').flush({
      task: {
        id: 'task-1',
        tenant_id: 'tenant-1',
        project_id: 'project-1',
        title: 'Review onboarding',
        description: '',
        status: 'TODO',
        priority: 'MEDIUM',
        assigned_user_id: 'member-1',
        created_at: '2026-07-01T10:00:00Z',
        updated_at: '2026-07-01T10:00:00Z',
      },
    });
    http.expectOne('http://localhost:8080/api/v1/projects/project-1').flush({
      project: {
        id: 'project-1',
        tenant_id: 'tenant-1',
        name: 'Website refresh',
        description: '',
        status: 'ACTIVE',
        created_at: '2026-07-01T10:00:00Z',
        updated_at: '2026-07-01T10:00:00Z',
      },
    });
    http
      .expectOne((request) => request.url === 'http://localhost:8080/api/v1/projects/project-1/members')
      .flush({
        members: [],
        page: 1,
        page_size: 100,
        total: 0,
      });
    http.expectOne('http://localhost:8080/api/v1/tasks/task-1/comments').flush({ comments: [] });
    http.expectOne('http://localhost:8080/api/v1/tasks/task-1/attachments').flush({ attachments: [] });
    fixture.detectChanges();

    expect(fixture.nativeElement.textContent).toContain('PDF, JPEG, PNG, plain text, Word (.doc), and Word (.docx)');
    expect(fixture.nativeElement.textContent).toContain('Maximum file size: 10 MB');

    const file = new File(['report body'], 'report.txt', { type: 'text/plain' });
    const fileInput = fixture.nativeElement.querySelector('#task-attachment-file') as HTMLInputElement;
    Object.defineProperty(fileInput, 'files', { configurable: true, value: [file] });
    fileInput.dispatchEvent(new Event('change'));
    fixture.detectChanges();
    expect(fixture.nativeElement.textContent).toContain('report.txt');

    fixture.nativeElement
      .querySelector('.task-attachment-form')
      .dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    const upload = http.expectOne('http://localhost:8080/api/v1/tasks/task-1/attachments');
    expect(upload.request.method).toBe('POST');
    expect(upload.request.body).toBeInstanceOf(FormData);
    const uploadBody = upload.request.body;
    if (!(uploadBody instanceof FormData)) {
      throw new Error('Expected the upload request body to be multipart form data.');
    }
    const uploadedFile = uploadBody.get('file');
    expect(uploadedFile).toBeInstanceOf(File);
    if (!(uploadedFile instanceof File)) {
      throw new Error('Expected the multipart form to contain a file.');
    }
    expect(uploadedFile.name).toBe(file.name);
    expect(uploadedFile.size).toBe(file.size);
    upload.flush(
      { error: { code: 'unsupported_media_type', message: 'This file type is not allowed.' } },
      { status: 415, statusText: 'Unsupported Media Type' },
    );
    fixture.detectChanges();
    expect(fixture.nativeElement.textContent).toContain('This file type is not allowed.');

    fixture.nativeElement
      .querySelector('.task-attachment-form')
      .dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    const retryUpload = http.expectOne('http://localhost:8080/api/v1/tasks/task-1/attachments');
    retryUpload.event({ type: HttpEventType.UploadProgress, loaded: 5, total: 10 });
    fixture.detectChanges();
    expect(fixture.nativeElement.textContent).toContain('50% uploaded');

    retryUpload.flush({
      attachment: {
        id: 'attachment-1',
        task_id: 'task-1',
        original_filename: 'report.txt',
        content_type: 'text/plain',
        size_bytes: 11,
        uploaded_by: { id: 'member-1', name: 'Team Member', email: 'member@example.com' },
        created_at: '2026-07-01T10:00:00Z',
      },
    });
    http.expectOne('http://localhost:8080/api/v1/tasks/task-1/attachments').flush({
      attachments: [
        {
          id: 'attachment-1',
          task_id: 'task-1',
          original_filename: 'report.txt',
          content_type: 'text/plain',
          size_bytes: 11,
          uploaded_by: { id: 'member-1', name: 'Team Member', email: 'member@example.com' },
          created_at: '2026-07-01T10:00:00Z',
        },
      ],
    });
    fixture.detectChanges();

    expect(fixture.nativeElement.textContent).toContain('File uploaded.');
    expect(fixture.nativeElement.textContent).toContain('report.txt');
    expect(fixture.nativeElement.textContent).toContain('11 B');
    expect(fixture.nativeElement.textContent).toContain('Team Member');
  });
});
