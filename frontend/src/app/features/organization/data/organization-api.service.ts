import { HttpClient } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import type { Observable } from 'rxjs';
import { API_BASE_URL } from '../../../core/api/api-base-url';
import type { OrganizationProfile, UpdateOrganizationProfileRequest } from '../models/organization-profile.models';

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
}
