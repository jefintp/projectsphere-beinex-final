import { HttpClient, HttpParams } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { EMPTY, expand, reduce, type Observable } from 'rxjs';
import { API_BASE_URL } from '../../../core/api/api-base-url';
import type {
  OrganizationProfile,
  OrganizationUser,
  OrganizationUserListResponse,
  UpdateOrganizationProfileRequest,
} from '../models/organization-profile.models';

@Injectable({ providedIn: 'root' })
export class OrganizationApiService {
  private readonly http = inject(HttpClient);
  private readonly organizationUrl = `${inject(API_BASE_URL).replace(/\/+$/, '')}/api/v1/organization`;

  getProfile(): Observable<{ organization: OrganizationProfile }> {
    return this.http.get<{ organization: OrganizationProfile }>(this.organizationUrl);
  }

  updateProfile(request: UpdateOrganizationProfileRequest): Observable<{ organization: OrganizationProfile }> {
    return this.http.patch<{ organization: OrganizationProfile }>(this.organizationUrl, request);
  }

  listProjectManagers(): Observable<OrganizationUser[]> {
    const pageSize = 100;
    const listPage = (page: number): Observable<OrganizationUserListResponse> => {
      const params = new HttpParams().set('page', page).set('page_size', pageSize).set('role_code', 'PROJECT_MANAGER');
      return this.http.get<OrganizationUserListResponse>(`${this.organizationUrl}/users`, { params });
    };
    return listPage(1).pipe(
      expand((response) => (response.page * response.page_size < response.total ? listPage(response.page + 1) : EMPTY)),
      reduce((users, response) => users.concat(response.users), [] as OrganizationUser[]),
    );
  }
}
