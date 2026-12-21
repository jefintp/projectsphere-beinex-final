import { HttpClient } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { Observable } from 'rxjs';
import { API_BASE_URL } from '../../../core/api/api-base-url';
import type { OrganizationAuditLogListResponse } from '../models/organization-audit.models';

@Injectable({ providedIn: 'root' })
export class OrganizationAuditApiService {
  private readonly http = inject(HttpClient);
  private readonly apiBaseUrl = inject(API_BASE_URL).replace(/\/+$/, '');

  list(): Observable<OrganizationAuditLogListResponse> {
    return this.http.get<OrganizationAuditLogListResponse>(`${this.apiBaseUrl}/api/v1/audit-logs`);
  }
}
