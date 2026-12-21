import { HttpClient, HttpParams } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import type { Observable } from 'rxjs';
import { API_BASE_URL } from '../../../core/api/api-base-url';
import type {
  CreateTaskRequest,
  Task,
  TaskListQuery,
  TaskListResponse,
  TaskStatusRequest,
  UpdateTaskRequest,
} from '../models/task.models';

@Injectable({ providedIn: 'root' })
export class TaskApiService {
  private readonly http = inject(HttpClient);
  private readonly apiBaseUrl = inject(API_BASE_URL).replace(/\/+$/, '');
  private readonly tasksUrl = `${this.apiBaseUrl}/api/v1/tasks`;

  listTasks(query: TaskListQuery): Observable<TaskListResponse> {
    let params = new HttpParams()
      .set('sort_by', query.sort_by)
      .set('sort_order', query.sort_order)
      .set('page', query.page)
      .set('page_size', query.page_size);
    const optionalParams: [string, string | undefined][] = [
      ['q', query.q],
      ['project_id', query.project_id],
      ['status', query.status],
      ['priority', query.priority],
      ['assigned_user_id', query.assigned_user_id],
      ['due_after', query.due_after],
      ['due_before', query.due_before],
    ];
    for (const [key, value] of optionalParams) {
      if (value !== undefined) {
        params = params.set(key, value);
      }
    }
    return this.http.get<TaskListResponse>(this.tasksUrl, { params });
  }

  getTask(taskId: string): Observable<{ task: Task }> {
    return this.http.get<{ task: Task }>(`${this.tasksUrl}/${encodeURIComponent(taskId)}`);
  }

  createTask(request: CreateTaskRequest): Observable<{ task: Task }> {
    return this.http.post<{ task: Task }>(this.tasksUrl, request);
  }

  updateTask(taskId: string, request: UpdateTaskRequest): Observable<{ task: Task }> {
    return this.http.put<{ task: Task }>(`${this.tasksUrl}/${encodeURIComponent(taskId)}`, request);
  }

  deleteTask(taskId: string): Observable<void> {
    return this.http.delete<void>(`${this.tasksUrl}/${encodeURIComponent(taskId)}`);
  }

  assignTask(taskId: string, assignedUserId: string): Observable<{ task: Task }> {
    return this.http.patch<{ task: Task }>(`${this.tasksUrl}/${encodeURIComponent(taskId)}/assignee`, {
      assigned_user_id: assignedUserId,
    });
  }

  updateTaskStatus(taskId: string, request: TaskStatusRequest): Observable<{ task: Task }> {
    return this.http.patch<{ task: Task }>(`${this.tasksUrl}/${encodeURIComponent(taskId)}/status`, request);
  }
}
