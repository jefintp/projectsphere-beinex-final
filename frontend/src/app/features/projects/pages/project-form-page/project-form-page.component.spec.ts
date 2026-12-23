import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { Component, signal, type WritableSignal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { API_BASE_URL } from '../../../../core/api/api-base-url';
import { AuthService } from '../../../../core/auth/auth.service';
import type { AuthenticatedUser } from '../../../../core/auth/auth.models';
import { ProjectFormPageComponent } from './project-form-page.component';

@Component({ selector: 'app-project-route-stub', standalone: true, template: '' })
class ProjectRouteStubComponent {}

describe('ProjectFormPageComponent', () => {
  let http: HttpTestingController;
  let currentUser: WritableSignal<AuthenticatedUser | null>;

  beforeEach(async () => {
    currentUser = signal<AuthenticatedUser | null>(null);
    await TestBed.configureTestingModule({
      imports: [ProjectFormPageComponent],
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        provideRouter([{ path: 'projects/:projectId', component: ProjectRouteStubComponent }]),
        { provide: API_BASE_URL, useValue: 'http://localhost:8080' },
        { provide: AuthService, useValue: { currentUser } },
      ],
    }).compileComponents();
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('requires Organization Admins to choose an active Project Manager', async () => {
    currentUser.set({
      id: 'admin-1',
      name: 'Organization Admin',
      email: 'admin@example.com',
      role: 'ORGANIZATION_ADMIN',
      tenant_id: 'tenant-1',
    });
    const fixture = TestBed.createComponent(ProjectFormPageComponent);
    fixture.detectChanges();

    const managersRequest = http.expectOne(
      (request) =>
        request.url === 'http://localhost:8080/api/v1/organization/users' &&
        request.params.get('role_code') === 'PROJECT_MANAGER',
    );
    expect(managersRequest.request.params.get('page_size')).toBe('100');
    managersRequest.flush({
      users: [
        {
          id: 'manager-1',
          name: 'Project Manager',
          email: 'manager@example.com',
          role_code: 'PROJECT_MANAGER',
          membership_status: 'ACTIVE',
        },
      ],
      page: 1,
      page_size: 100,
      total: 1,
    });
    fixture.detectChanges();

    const name = fixture.nativeElement.querySelector('input[formControlName="name"]') as HTMLInputElement;
    name.value = 'Admin created project';
    name.dispatchEvent(new Event('input'));
    const managerSelect = fixture.nativeElement.querySelector(
      'select[formControlName="project_manager_id"]',
    ) as HTMLSelectElement;
    managerSelect.value = 'manager-1';
    managerSelect.dispatchEvent(new Event('change'));
    fixture.detectChanges();
    (fixture.nativeElement.querySelector('button[type="submit"]') as HTMLButtonElement).click();

    const createRequest = http.expectOne('http://localhost:8080/api/v1/projects');
    expect(createRequest.request.body).toMatchObject({
      name: 'Admin created project',
      project_manager_id: 'manager-1',
    });
    createRequest.flush({ project: { id: 'project-1' } });
    await fixture.whenStable();
  });

  it('constrains both date calendars and blocks an end date before the start date', async () => {
    const fixture = TestBed.createComponent(ProjectFormPageComponent);
    fixture.detectChanges();

    const name = fixture.nativeElement.querySelector('input[formControlName="name"]') as HTMLInputElement;
    const startDate = fixture.nativeElement.querySelector('input[formControlName="start_date"]') as HTMLInputElement;
    const endDate = fixture.nativeElement.querySelector('input[formControlName="end_date"]') as HTMLInputElement;
    name.value = 'Calendar validation';
    name.dispatchEvent(new Event('input'));
    startDate.value = '2026-03-10';
    startDate.dispatchEvent(new Event('input'));
    endDate.value = '2026-03-09';
    endDate.dispatchEvent(new Event('input'));
    fixture.detectChanges();

    expect(startDate.getAttribute('max')).toBe('2026-03-09');
    expect(endDate.getAttribute('min')).toBe('2026-03-10');
    (fixture.nativeElement.querySelector('button[type="submit"]') as HTMLButtonElement).click();
    fixture.detectChanges();
    expect(fixture.nativeElement.textContent).toContain('End date cannot be before the start date.');
    http.expectNone('http://localhost:8080/api/v1/projects');

    endDate.value = '2026-03-10';
    endDate.dispatchEvent(new Event('input'));
    fixture.detectChanges();
    expect(fixture.nativeElement.textContent).not.toContain('End date cannot be before the start date.');

    (fixture.nativeElement.querySelector('button[type="submit"]') as HTMLButtonElement).click();
    const request = http.expectOne('http://localhost:8080/api/v1/projects');
    expect(request.request.body).toMatchObject({ start_date: '2026-03-10', end_date: '2026-03-10' });
    request.flush({ project: { id: 'project-1' } });
    await fixture.whenStable();
  });
});
