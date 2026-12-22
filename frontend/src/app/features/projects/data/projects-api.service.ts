import { HttpClient, HttpParams } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import type { Observable } from 'rxjs';
import { API_BASE_URL } from '../../../core/api/api-base-url';
import type {
  EligibleMemberListResponse,
  AddProjectMemberResponse,
  Project,
  ProjectListQuery,
  ProjectListResponse,
  ProjectMemberListResponse,
  ProjectRequest,
  TaskListResponse,
} from '../models/project.models';

@Injectable({ providedIn: 'root' })
export class ProjectsApiService {
  private readonly http = inject(HttpClient);
  private readonly apiBaseUrl = inject(API_BASE_URL).replace(/\/+$/, '');
  private readonly projectsUrl = `${this.apiBaseUrl}/api/v1/projects`;
  private readonly tasksUrl = `${this.apiBaseUrl}/api/v1/tasks`;

  listProjects(query: ProjectListQuery): Observable<ProjectListResponse> {
    let params = new HttpParams()
      .set('sort_by', query.sort_by)
      .set('sort_order', query.sort_order)
      .set('page', query.page)
      .set('page_size', query.page_size);
    if (query.q) {
      params = params.set('q', query.q);
    }
    if (query.status) {
      params = params.set('status', query.status);
    }
    if (query.priority) {
      params = params.set('priority', query.priority);
    }
    return this.http.get<ProjectListResponse>(this.projectsUrl, { params });
  }

  getProject(projectId: string): Observable<{ project: Project }> {
    return this.http.get<{ project: Project }>(`${this.projectsUrl}/${encodeURIComponent(projectId)}`);
  }

  createProject(request: ProjectRequest): Observable<{ project: Project }> {
    return this.http.post<{ project: Project }>(this.projectsUrl, request);
  }

  updateProject(projectId: string, request: ProjectRequest): Observable<{ project: Project }> {
    return this.http.put<{ project: Project }>(`${this.projectsUrl}/${encodeURIComponent(projectId)}`, request);
  }

  archiveProject(projectId: string): Observable<void> {
    return this.http.delete<void>(`${this.projectsUrl}/${encodeURIComponent(projectId)}`);
  }

  listMembers(projectId: string, page = 1, pageSize = 20): Observable<ProjectMemberListResponse> {
    const params = new HttpParams().set('page', page).set('page_size', pageSize);
    return this.http.get<ProjectMemberListResponse>(`${this.projectsUrl}/${encodeURIComponent(projectId)}/members`, {
      params,
    });
  }

  listEligibleMembers(projectId: string, search = ''): Observable<EligibleMemberListResponse> {
    let params = new HttpParams().set('page', 1).set('page_size', 100);
    if (search.trim()) {
      params = params.set('q', search.trim());
    }
    return this.http.get<EligibleMemberListResponse>(
      `${this.projectsUrl}/${encodeURIComponent(projectId)}/eligible-members`,
      { params },
    );
  }

  addMember(projectId: string, userId: string): Observable<AddProjectMemberResponse> {
    return this.http.post<AddProjectMemberResponse>(`${this.projectsUrl}/${encodeURIComponent(projectId)}/members`, {
      user_id: userId,
    });
  }

  removeMember(projectId: string, userId: string): Observable<void> {
    return this.http.delete<void>(
      `${this.projectsUrl}/${encodeURIComponent(projectId)}/members/${encodeURIComponent(userId)}`,
    );
  }

  listProjectTasks(projectId: string): Observable<TaskListResponse> {
    const params = new HttpParams()
      .set('project_id', projectId)
      .set('page', 1)
      .set('page_size', 100)
      .set('sort_by', 'updated_at')
      .set('sort_order', 'desc');
    return this.http.get<TaskListResponse>(this.tasksUrl, { params });
  }

  getCompletedTaskCount(projectId: string): Observable<TaskListResponse> {
    const params = new HttpParams()
      .set('project_id', projectId)
      .set('status', 'COMPLETED')
      .set('page', 1)
      .set('page_size', 1)
      .set('sort_by', 'updated_at')
      .set('sort_order', 'desc');
    return this.http.get<TaskListResponse>(this.tasksUrl, { params });
  }
}
