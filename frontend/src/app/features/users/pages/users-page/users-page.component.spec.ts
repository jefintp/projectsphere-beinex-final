import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { API_BASE_URL } from '../../../../core/api/api-base-url';
import type { OrganizationUser, OrganizationUserListResponse } from '../../models/user.models';
import { UsersPageComponent } from './users-page.component';

const apiBaseUrl = 'http://localhost:8080';
const testUser: OrganizationUser = {
  id: 'user-1',
  name: 'Taylor User',
  email: 'taylor@example.com',
  role_code: 'TEAM_MEMBER',
  membership_status: 'ACTIVE',
  created_at: '2026-01-01T00:00:00Z',
  updated_at: '2026-01-01T00:00:00Z',
};

function listResponse(users: OrganizationUser[], total = users.length): OrganizationUserListResponse {
  return { users, total, page: 1, page_size: 20 };
}

describe('UsersPageComponent', () => {
  let http: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [provideHttpClient(), provideHttpClientTesting(), { provide: API_BASE_URL, useValue: apiBaseUrl }],
    });
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('loads and renders organization users from the tenant-scoped users endpoint', () => {
    const fixture = TestBed.createComponent(UsersPageComponent);
    fixture.detectChanges();

    const request = http.expectOne(
      (candidate) =>
        candidate.url === `${apiBaseUrl}/api/v1/organization/users` &&
        candidate.params.get('page') === '1' &&
        candidate.params.get('page_size') === '20',
    );
    expect(request.request.method).toBe('GET');
    request.flush(listResponse([testUser]));
    fixture.detectChanges();

    expect(fixture.nativeElement.textContent).toContain('Taylor User');
    expect(fixture.nativeElement.textContent).toContain('taylor@example.com');
    expect(fixture.nativeElement.textContent).toContain('Active');
  });

  it('creates a user with the selected tenant role and reloads the list', () => {
    const fixture = TestBed.createComponent(UsersPageComponent);
    fixture.detectChanges();
    http.expectOne(`${apiBaseUrl}/api/v1/organization/users?page=1&page_size=20`).flush(listResponse([]));
    fixture.detectChanges();

    const addButton: unknown = fixture.nativeElement.querySelector('button');
    if (!(addButton instanceof HTMLButtonElement)) {
      throw new Error('Add user button was not rendered.');
    }
    addButton.click();
    fixture.detectChanges();

    const setInput = (selector: string, value: string): void => {
      const input = fixture.nativeElement.querySelector(selector);
      if (!(input instanceof HTMLInputElement)) {
        throw new Error(`Input not found: ${selector}`);
      }
      input.value = value;
      input.dispatchEvent(new Event('input'));
    };
    setInput('input[formControlName="name"]', 'New Member');
    setInput('input[formControlName="email"]', 'new@example.com');
    setInput('input[formControlName="password"]', 'a-long-password');
    const form = fixture.nativeElement.querySelector('form');
    if (!(form instanceof HTMLFormElement)) {
      throw new Error('Create user form was not rendered.');
    }
    form.dispatchEvent(new Event('submit'));
    fixture.detectChanges();

    const createRequest = http.expectOne(`${apiBaseUrl}/api/v1/organization/users`);
    expect(createRequest.request.method).toBe('POST');
    expect(createRequest.request.body).toEqual({
      name: 'New Member',
      email: 'new@example.com',
      password: 'a-long-password',
      role_code: 'TEAM_MEMBER',
    });
    createRequest.flush({ user: { ...testUser, id: 'user-2', name: 'New Member', email: 'new@example.com' } });

    http
      .expectOne(`${apiBaseUrl}/api/v1/organization/users?page=1&page_size=20`)
      .flush(listResponse([{ ...testUser, id: 'user-2', name: 'New Member', email: 'new@example.com' }]));
    fixture.detectChanges();
    expect(fixture.nativeElement.textContent).toContain('New Member was added to the organization.');
    expect(fixture.nativeElement.textContent).toContain('new@example.com');
  });
});
