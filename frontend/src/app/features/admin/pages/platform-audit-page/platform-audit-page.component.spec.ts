import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { API_BASE_URL } from '../../../../core/api/api-base-url';
import { PlatformAuditPageComponent } from './platform-audit-page.component';

describe('PlatformAuditPageComponent', () => {
  let http: HttpTestingController;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [PlatformAuditPageComponent],
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        { provide: API_BASE_URL, useValue: 'http://localhost:8080' },
      ],
    }).compileComponents();
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('loads platform audit events on its own page', () => {
    const fixture = TestBed.createComponent(PlatformAuditPageComponent);
    fixture.detectChanges();

    http.expectOne('http://localhost:8080/api/v1/admin/organizations').flush({
      organizations: [
        {
          id: 'tenant-1',
          slug: 'northwind',
          name: 'Northwind',
          contact_name: '',
          contact_email: '',
          contact_phone: '',
          status: 'ACTIVE',
          created_at: '2026-03-01T10:00:00Z',
          updated_at: '2026-03-05T10:00:00Z',
        },
      ],
    });
    const request = http.expectOne('http://localhost:8080/api/v1/admin/audit-logs');
    expect(request.request.method).toBe('GET');
    request.flush({
      logs: [
        {
          id: 'audit-1',
          action: 'organization_created',
          entity_type: 'TENANT',
          entity_id: 'tenant-1',
          actor_user_id: 'admin-1',
          created_at: '2026-03-01T10:00:00Z',
        },
      ],
      page: 1,
      page_size: 20,
      total: 1,
    });
    fixture.detectChanges();

    expect(fixture.nativeElement.textContent).toContain('organization created');
    const textContent = (fixture.nativeElement.textContent as string).replace(/\s+/g, ' ');
    expect(textContent).toContain('Tenant: Northwind · ID: tenant-1');
    expect(fixture.nativeElement.textContent).toContain('Actor ID: admin-1');
  });
});
