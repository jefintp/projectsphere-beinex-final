import { HttpClient, HttpParams } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import type { Observable } from 'rxjs';
import { API_BASE_URL } from '../../../core/api/api-base-url';
import type {
  CreateOrganizationUserRequest,
  OrganizationUser,
  OrganizationUserListResponse,
  TenantRole,
  UpdateOrganizationUserRequest,
} from '../models/user.models';

@Injectable({ providedIn: 'root' })
export class UsersApiService {
  private readonly http = inject(HttpClient);
  private readonly usersUrl = `${inject(API_BASE_URL).replace(/\/+$/, '')}/api/v1/organization/users`;

  list(page: number, pageSize: number): Observable<OrganizationUserListResponse> {
    const params = new HttpParams().set('page', page).set('page_size', pageSize);
    return this.http.get<OrganizationUserListResponse>(this.usersUrl, { params });
  }

  create(request: CreateOrganizationUserRequest): Observable<{ user: OrganizationUser }> {
    return this.http.post<{ user: OrganizationUser }>(this.usersUrl, request);
  }

  update(userId: string, request: UpdateOrganizationUserRequest): Observable<{ user: OrganizationUser }> {
    return this.http.patch<{ user: OrganizationUser }>(`${this.usersUrl}/${encodeURIComponent(userId)}`, request);
  }

  changeRole(userId: string, roleCode: TenantRole): Observable<{ user: OrganizationUser }> {
    return this.http.patch<{ user: OrganizationUser }>(`${this.usersUrl}/${encodeURIComponent(userId)}/role`, {
      role_code: roleCode,
    });
  }

  setActive(userId: string, active: boolean): Observable<{ user: OrganizationUser }> {
    const action = active ? 'activate' : 'deactivate';
    return this.http.post<{ user: OrganizationUser }>(`${this.usersUrl}/${encodeURIComponent(userId)}/${action}`, null);
  }
}
