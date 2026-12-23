import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { signal, type WritableSignal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import type { AuthenticatedUser } from '../../../../core/auth/auth.models';
import { AuthService } from '../../../../core/auth/auth.service';
import { API_BASE_URL } from '../../../../core/api/api-base-url';
import { ProjectsPageComponent } from './projects-page.component';

describe('ProjectsPageComponent', () => {
  let http: HttpTestingController;
  let currentUser: WritableSignal<AuthenticatedUser | null>;

  beforeEach(async () => {
    currentUser = signal<AuthenticatedUser | null>({
      id: 'member-1',
      name: 'Team Member',
      email: 'member@example.com',
      role: 'TEAM_MEMBER',
    });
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
            currentUser,
          },
        },
      ],
    }).compileComponents();
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('renders tenant-visible projects and applies search, filters, and sorting without management actions', async () => {
    const fixture = TestBed.createComponent(ProjectsPageComponent);
    fixture.detectChanges();

    const initialRequest = http.expectOne(
      (request) => request.url === 'http://localhost:8080/api/v1/projects' && !request.params.has('tenant_id'),
    );
    expect(initialRequest.request.method).toBe('GET');
    expect(initialRequest.request.params.get('sort_by')).toBe('updated_at');
    expect(initialRequest.request.params.get('sort_order')).toBe('desc');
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
    expect(fixture.nativeElement.textContent).not.toContain('Refresh the customer portal.');
    expect(fixture.nativeElement.textContent).toContain('Project Manager');
    expect(fixture.nativeElement.textContent).toContain('high');
    expect(fixture.nativeElement.textContent).not.toContain('Create project');
    expect(fixture.nativeElement.querySelector('.row-actions [aria-label="View Website refresh"]')).not.toBeNull();
    expect(fixture.nativeElement.querySelector('.row-actions [aria-label="Edit Website refresh"]')).toBeNull();
    expect(fixture.nativeElement.querySelector('.row-actions [aria-label="Archive Website refresh"]')).toBeNull();

    const search = fixture.nativeElement.querySelector('input[type="search"]') as HTMLInputElement;
    search.value = 'website';
    search.dispatchEvent(new Event('input'));
    const priority = fixture.nativeElement.querySelector('select[formControlName="priority"]') as HTMLSelectElement;
    priority.value = 'HIGH';
    priority.dispatchEvent(new Event('change'));
    const sort = fixture.nativeElement.querySelector('select[formControlName="sort"]') as HTMLSelectElement;
    sort.value = 'name-asc';
    sort.dispatchEvent(new Event('change'));
    fixture.detectChanges();
    await new Promise((resolve) => setTimeout(resolve, 500));
    fixture.detectChanges();

    const searchRequest = http.expectOne(
      (request) => request.url === 'http://localhost:8080/api/v1/projects' && request.params.get('q') === 'website',
    );
    expect(searchRequest.request.params.get('page')).toBe('1');
    expect(searchRequest.request.params.get('priority')).toBe('HIGH');
    expect(searchRequest.request.params.get('sort_by')).toBe('name');
    expect(searchRequest.request.params.get('sort_order')).toBe('asc');
    expect(searchRequest.request.params.has('tenant_id')).toBe(false);
    searchRequest.flush({ projects: [], page: 1, page_size: 10, total: 0 });
    fixture.detectChanges();

    expect(fixture.nativeElement.textContent).toContain('No projects found');
    expect(fixture.nativeElement.textContent).toContain('Clear filters');
  });

  it('uses accessible icons for project actions available to Organization Admins', () => {
    currentUser.set({
      id: 'admin-1',
      name: 'Organization Admin',
      email: 'admin@example.com',
      role: 'ORGANIZATION_ADMIN',
    });
    const fixture = TestBed.createComponent(ProjectsPageComponent);
    fixture.detectChanges();

    http
      .expectOne(
        (request) => request.url === 'http://localhost:8080/api/v1/projects' && !request.params.has('tenant_id'),
      )
      .flush({
        projects: [
          {
            id: 'project-1',
            tenant_id: 'tenant-1',
            name: 'Website refresh',
            description: 'Refresh the customer portal.',
            status: 'ACTIVE',
            priority: 'HIGH',
            project_managers: [],
            created_at: '2026-03-01T10:00:00Z',
            updated_at: '2026-03-05T10:00:00Z',
          },
        ],
        page: 1,
        page_size: 10,
        total: 1,
      });
    fixture.detectChanges();

    const actions = Array.from(
      fixture.nativeElement.querySelectorAll('.row-actions a, .row-actions button'),
    ) as HTMLElement[];
    expect(actions.map((action) => action.getAttribute('aria-label'))).toEqual([
      'View Website refresh',
      'Edit Website refresh',
      'Archive Website refresh',
    ]);
    expect(fixture.nativeElement.querySelectorAll('.row-actions svg')).toHaveLength(3);
    expect(fixture.nativeElement.querySelector('.row-actions')?.textContent?.trim()).toBe('');
  });

  it('shows the workspace-specific empty state and creation actions for Organization Admins', () => {
    currentUser.set({
      id: 'admin-1',
      name: 'Organization Admin',
      email: 'admin@example.com',
      role: 'ORGANIZATION_ADMIN',
      organization_name: 'UST',
    });
    const fixture = TestBed.createComponent(ProjectsPageComponent);
    fixture.detectChanges();

    http
      .expectOne(
        (request) => request.url === 'http://localhost:8080/api/v1/projects' && !request.params.has('tenant_id'),
      )
      .flush({ projects: [], page: 1, page_size: 10, total: 0 });
    fixture.detectChanges();

    expect(fixture.nativeElement.textContent).toContain('Find and manage projects across UST.');
    expect(fixture.nativeElement.textContent).toContain('No projects yet');
    expect(fixture.nativeElement.textContent).toContain(
      'Create your first project to start organizing work across UST.',
    );
    expect(fixture.nativeElement.querySelectorAll('a[href="/projects/new"]')).toHaveLength(2);
  });
});
