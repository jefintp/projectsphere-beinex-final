import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { ActivatedRoute, provideRouter } from '@angular/router';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import type { AuthenticatedUser } from '../../../../core/auth/auth.models';
import { AuthService } from '../../../../core/auth/auth.service';
import { API_BASE_URL } from '../../../../core/api/api-base-url';
import { ProjectDetailPageComponent } from './project-detail-page.component';

describe('ProjectDetailPageComponent', () => {
  let http: HttpTestingController;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [ProjectDetailPageComponent],
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        provideRouter([]),
        { provide: API_BASE_URL, useValue: 'http://localhost:8080' },
        {
          provide: ActivatedRoute,
          useValue: { snapshot: { paramMap: { get: () => 'project-1' } } },
        },
        {
          provide: AuthService,
          useValue: {
            currentUser: signal<AuthenticatedUser | null>({
              id: 'manager-1',
              name: 'Project Manager',
              email: 'manager@example.com',
              role: 'PROJECT_MANAGER',
            }),
          },
        },
      ],
    }).compileComponents();
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('fetches eligible users once and filters them locally as the search text changes', () => {
    const fixture = TestBed.createComponent(ProjectDetailPageComponent);
    fixture.detectChanges();

    http.expectOne('http://localhost:8080/api/v1/projects/project-1').flush({
      project: {
        id: 'project-1',
        tenant_id: 'tenant-1',
        name: 'Website refresh',
        description: 'Refresh the customer portal.',
        status: 'ACTIVE',
        priority: 'HIGH',
        created_at: '2026-03-01T10:00:00Z',
        updated_at: '2026-03-05T10:00:00Z',
      },
    });
    http
      .expectOne(
        (request) =>
          request.url === 'http://localhost:8080/api/v1/projects/project-1/members' &&
          request.params.get('page_size') === '20',
      )
      .flush({ members: [], page: 1, page_size: 20, total: 0 });
    http
      .expectOne(
        (request) =>
          request.url === 'http://localhost:8080/api/v1/tasks' &&
          request.params.get('project_id') === 'project-1' &&
          !request.params.has('status'),
      )
      .flush({ tasks: [], page: 1, page_size: 100, total: 0 });
    http
      .expectOne(
        (request) =>
          request.url === 'http://localhost:8080/api/v1/tasks' &&
          request.params.get('project_id') === 'project-1' &&
          request.params.get('status') === 'COMPLETED',
      )
      .flush({ tasks: [], page: 1, page_size: 1, total: 0 });

    const eligibleUsersRequest = http.expectOne(
      (request) =>
        request.url === 'http://localhost:8080/api/v1/projects/project-1/eligible-members' &&
        request.params.get('page') === '1' &&
        request.params.get('page_size') === '100',
    );
    expect(eligibleUsersRequest.request.params.has('q')).toBe(false);
    eligibleUsersRequest.flush({
      users: [
        {
          user: { id: 'user-1', name: 'Alex Morgan', email: 'alex@example.com' },
          role_code: 'TEAM_MEMBER',
        },
        {
          user: { id: 'user-2', name: 'Dinu Shibuchan', email: 'dinu@example.com' },
          role_code: 'TEAM_MEMBER',
        },
      ],
      page: 1,
      page_size: 100,
      total: 2,
    });
    fixture.detectChanges();

    const search = fixture.nativeElement.querySelector('#eligible-member-search') as HTMLInputElement;
    for (const value of ['d', 'di', 'dinu']) {
      search.value = value;
      search.dispatchEvent(new Event('input'));
      fixture.detectChanges();

      expect(fixture.nativeElement.textContent).toContain('Dinu Shibuchan');
      expect(fixture.nativeElement.textContent).not.toContain('Alex Morgan');
      http.expectNone((request) => request.url === 'http://localhost:8080/api/v1/projects/project-1/eligible-members');
    }

    const suggestion = fixture.nativeElement.querySelector('.eligible-option') as HTMLButtonElement;
    suggestion.click();
    fixture.detectChanges();

    expect(search.value).toBe('Dinu Shibuchan · dinu@example.com');
    expect(
      (fixture.nativeElement.querySelector('.eligible-search .primary-button') as HTMLButtonElement).disabled,
    ).toBe(false);
  });
});
