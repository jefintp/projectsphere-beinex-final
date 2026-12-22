import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { API_BASE_URL } from '../../../../core/api/api-base-url';
import { AdminPageComponent } from './admin-page.component';

describe('AdminPageComponent', () => {
  let http: HttpTestingController;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [AdminPageComponent],
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        { provide: API_BASE_URL, useValue: 'http://localhost:8080' },
      ],
    }).compileComponents();
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('loads and displays organization details when the organization name is clicked', () => {
    const fixture = TestBed.createComponent(AdminPageComponent);
    fixture.detectChanges();

    http.expectOne('http://localhost:8080/api/v1/admin/organizations').flush({
      organizations: [
        {
          id: 'tenant-1',
          slug: 'northwind',
          name: 'Northwind',
          contact_name: 'Alex Morgan',
          contact_email: 'alex@northwind.example',
          contact_phone: '+1-555-0100',
          status: 'ACTIVE',
          created_at: '2026-03-01T10:00:00Z',
          updated_at: '2026-03-05T10:00:00Z',
        },
      ],
    });
    fixture.detectChanges();
    expect(fixture.nativeElement.textContent).toContain('Tenant ID: tenant-1');
    http.expectNone('http://localhost:8080/api/v1/admin/audit-logs');

    const organizationButton = fixture.nativeElement.querySelector('.organization-name-button') as HTMLButtonElement;
    organizationButton.click();
    fixture.detectChanges();

    const detailsRequest = http.expectOne('http://localhost:8080/api/v1/admin/organizations/tenant-1');
    expect(detailsRequest.request.method).toBe('GET');
    detailsRequest.flush({
      organization: {
        id: 'tenant-1',
        slug: 'northwind',
        name: 'Northwind',
        contact_name: 'Alex Morgan',
        contact_email: 'alex@northwind.example',
        contact_phone: '+1-555-0100',
        status: 'ACTIVE',
        created_at: '2026-03-01T10:00:00Z',
        updated_at: '2026-03-05T10:00:00Z',
      },
    });
    fixture.detectChanges();

    const details = fixture.nativeElement.querySelector('#organization-details') as HTMLElement;
    expect(details.textContent).toContain('Alex Morgan');
    expect(details.textContent).toContain('alex@northwind.example');
    expect(details.textContent).toContain('+1-555-0100');
    expect(details.textContent).toContain('ACTIVE');
  });
});
