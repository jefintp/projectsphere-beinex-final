import { HttpClient } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { Observable } from 'rxjs';
import { API_BASE_URL } from '../../../core/api/api-base-url';
import type {
  AuditLogListResponse,
  CreateOrganizationRequest,
  OrganizationsResponse,
  Organization,
} from '../models/admin.models';

@Injectable({ providedIn: 'root' })
export class AdminApiService {
  private readonly http = inject(HttpClient);
  private readonly baseUrl = `${inject(API_BASE_URL).replace(/\/+$/, '')}/api/v1/admin`;

  listOrganizations(): Observable<OrganizationsResponse> {
    return this.http.get<OrganizationsResponse>(`${this.baseUrl}/organizations`);
  }

  getOrganization(tenantId: string): Observable<{ organization: Organization }> {
    return this.http.get<{ organization: Organization }>(
      `${this.baseUrl}/organizations/${encodeURIComponent(tenantId)}`,
    );
  }

  createOrganization(request: CreateOrganizationRequest): Observable<{ organization: Organization }> {
    return this.http.post<{ organization: Organization }>(`${this.baseUrl}/organizations`, request);
  }

  setOrganizationStatus(tenantId: string, status: 'ACTIVE' | 'INACTIVE'): Observable<{ organization: Organization }> {
    return this.http.patch<{ organization: Organization }>(
      `${this.baseUrl}/organizations/${encodeURIComponent(tenantId)}/status`,
      { status },
    );
  }

  listAuditLogs(): Observable<AuditLogListResponse> {
    return this.http.get<AuditLogListResponse>(`${this.baseUrl}/audit-logs`);
  }
}
