import { HttpEventType } from '@angular/common/http';
import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { API_BASE_URL } from '../../../core/api/api-base-url';
import { TaskAttachmentsApiService } from './task-attachments-api.service';

describe('TaskAttachmentsApiService', () => {
  let api: TaskAttachmentsApiService;
  let http: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        { provide: API_BASE_URL, useValue: 'http://localhost:8080' },
      ],
    });
    api = TestBed.inject(TaskAttachmentsApiService);
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('lists attachments using the task-scoped endpoint', () => {
    api.listAttachments('task-1').subscribe();
    const request = http.expectOne('http://localhost:8080/api/v1/tasks/task-1/attachments');
    expect(request.request.method).toBe('GET');
    request.flush({ attachments: [] });
  });

  it('uploads a file as multipart form data and reports HTTP events', () => {
    const file = new File(['report body'], 'report.txt', { type: 'text/plain' });
    let responseEvent = false;
    api.uploadAttachment('task-1', file).subscribe((event) => {
      responseEvent ||= event.type === HttpEventType.Response;
    });
    const request = http.expectOne('http://localhost:8080/api/v1/tasks/task-1/attachments');
    expect(request.request.method).toBe('POST');
    expect(request.request.body).toBeInstanceOf(FormData);
    const body = request.request.body;
    if (!(body instanceof FormData)) {
      throw new Error('Expected the upload request body to be multipart form data.');
    }
    const uploadedFile = body.get('file');
    expect(uploadedFile).toBeInstanceOf(File);
    if (!(uploadedFile instanceof File)) {
      throw new Error('Expected the multipart form to contain a file.');
    }
    expect(uploadedFile.name).toBe('report.txt');
    expect(uploadedFile.size).toBe(file.size);
    expect(uploadedFile.type).toBe(file.type);
    expect(body.has('tenant_id')).toBe(false);
    request.flush({
      attachment: {
        id: 'attachment-1',
        task_id: 'task-1',
        original_filename: 'report.txt',
        content_type: 'text/plain',
        size_bytes: 11,
        uploaded_by: { id: 'user-1', name: 'Team Member', email: 'member@example.test' },
        created_at: '2026-07-01T10:00:00Z',
      },
    });
    expect(responseEvent).toBe(true);
  });

  it('downloads attachment content as a Blob', () => {
    let downloaded: Blob | undefined;
    api.downloadAttachment('task-1', 'attachment-1').subscribe((content) => {
      downloaded = content;
    });
    const request = http.expectOne('http://localhost:8080/api/v1/tasks/task-1/attachments/attachment-1');
    expect(request.request.method).toBe('GET');
    expect(request.request.responseType).toBe('blob');
    request.flush(new Blob(['report body'], { type: 'text/plain' }));
    expect(downloaded?.type).toBe('text/plain');
    expect(downloaded?.size).toBe(11);
  });
});
