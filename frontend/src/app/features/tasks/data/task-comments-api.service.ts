import { HttpClient } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import type { Observable } from 'rxjs';
import { API_BASE_URL } from '../../../core/api/api-base-url';
import type { CreateTaskCommentRequest, TaskComment, TaskCommentListResponse } from '../models/task-comment.models';

@Injectable({ providedIn: 'root' })
export class TaskCommentsApiService {
  private readonly http = inject(HttpClient);
  private readonly tasksUrl = `${inject(API_BASE_URL).replace(/\/+$/, '')}/api/v1/tasks`;

  listComments(taskId: string): Observable<TaskCommentListResponse> {
    return this.http.get<TaskCommentListResponse>(this.commentsUrl(taskId));
  }

  createComment(taskId: string, request: CreateTaskCommentRequest): Observable<{ comment: TaskComment }> {
    return this.http.post<{ comment: TaskComment }>(this.commentsUrl(taskId), request);
  }

  private commentsUrl(taskId: string): string {
    return `${this.tasksUrl}/${encodeURIComponent(taskId)}/comments`;
  }
}
