import { HttpClient } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import type { HttpEvent } from '@angular/common/http';
import type { Observable } from 'rxjs';
import { API_BASE_URL } from '../../../core/api/api-base-url';
import type { TaskAttachmentEnvelope, TaskAttachmentListResponse } from '../models/task-attachment.models';

@Injectable({ providedIn: 'root' })
export class TaskAttachmentsApiService {
  private readonly http = inject(HttpClient);
  private readonly tasksUrl = `${inject(API_BASE_URL).replace(/\/+$/, '')}/api/v1/tasks`;

  listAttachments(taskId: string): Observable<TaskAttachmentListResponse> {
    return this.http.get<TaskAttachmentListResponse>(this.attachmentsUrl(taskId));
  }

  uploadAttachment(taskId: string, file: File): Observable<HttpEvent<TaskAttachmentEnvelope>> {
    const formData = new FormData();
    formData.append('file', file, file.name);
    return this.http.post<TaskAttachmentEnvelope>(this.attachmentsUrl(taskId), formData, {
      observe: 'events',
      reportProgress: true,
    });
  }

  downloadAttachment(taskId: string, attachmentId: string): Observable<Blob> {
    return this.http.get(`${this.attachmentsUrl(taskId)}/${encodeURIComponent(attachmentId)}`, {
      responseType: 'blob',
    });
  }

  private attachmentsUrl(taskId: string): string {
    return `${this.tasksUrl}/${encodeURIComponent(taskId)}/attachments`;
  }
}
