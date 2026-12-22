import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import type { AuthenticatedUser } from '../../../../core/auth/auth.models';
import { AuthService } from '../../../../core/auth/auth.service';
import { API_BASE_URL } from '../../../../core/api/api-base-url';
import { ProjectsPageComponent } from './projects-page.component';

describe('ProjectsPageComponent', () => {
  let http: HttpTestingController;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [ProjectsPageComponent],
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        provideRouter([]),
        { provide: API_BASE_URL, useValue: 'http://localhost:8080' },
        {
          provide: AuthService,
          useValue: {
            currentUser: signal<AuthenticatedUser | null>({
              id: 'member-1',
              name: 'Team Member',
              email: 'member@example.com',
              role: 'TEAM_MEMBER',
            }),
          },
        },
      ],
    }).compileComponents();
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('renders tenant-visible projects and submits search filters without exposing management actions', () => {
    const fixture = TestBed.createComponent(ProjectsPageComponent);
    fixture.detectChanges();

    const initialRequest = http.expectOne(
      (request) => request.url === 'http://localhost:8080/api/v1/projects' && !request.params.has('tenant_id'),
    );
    expect(initialRequest.request.method).toBe('GET');
    initialRequest.flush({
      projects: [
        {
          id: 'project-1',
          tenant_id: 'tenant-1',
          name: 'Website refresh',
          description: 'Refresh the customer portal.',
          status: 'ACTIVE',
          priority: 'HIGH',
          project_managers: [{ id: 'manager-1', name: 'Project Manager', email: 'manager@example.com' }],
          created_at: '2026-03-01T10:00:00Z',
          updated_at: '2026-03-05T10:00:00Z',
        },
      ],
      page: 1,
      page_size: 10,
      total: 1,
    });
    fixture.detectChanges();

    expect(fixture.nativeElement.textContent).toContain('Website refresh');
    expect(fixture.nativeElement.textContent).toContain('Project Manager');
    expect(fixture.nativeElement.textContent).toContain('high');
    expect(fixture.nativeElement.textContent).not.toContain('Create project');
    expect(fixture.nativeElement.querySelector('.row-actions .text-button')).toBeNull();

    const search = fixture.nativeElement.querySelector('input[type="search"]') as HTMLInputElement;
    search.value = 'website';
    search.dispatchEvent(new Event('input'));
    const priority = fixture.nativeElement.querySelector('select[formControlName="priority"]') as HTMLSelectElement;
    priority.value = 'HIGH';
    priority.dispatchEvent(new Event('change'));
    fixture.detectChanges();
    (fixture.nativeElement.querySelector('form button[type="submit"]') as HTMLButtonElement).click();
    fixture.detectChanges();

    const searchRequest = http.expectOne(
      (request) => request.url === 'http://localhost:8080/api/v1/projects' && request.params.get('q') === 'website',
    );
    expect(searchRequest.request.params.get('page')).toBe('1');
    expect(searchRequest.request.params.get('priority')).toBe('HIGH');
    expect(searchRequest.request.params.has('tenant_id')).toBe(false);
    searchRequest.flush({ projects: [], page: 1, page_size: 10, total: 0 });
    fixture.detectChanges();

    expect(fixture.nativeElement.textContent).toContain('No projects found');
  });
});
