import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { Component } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { NavigationEnd, provideRouter, Router } from '@angular/router';
import { filter, firstValueFrom, take } from 'rxjs';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { API_BASE_URL } from '../api/api-base-url';
import { authInterceptor } from '../interceptors/auth.interceptor';
import { AuthProfileService } from './auth-profile.service';
import { AuthService } from './auth.service';
import type { AuthResponse, AuthenticatedProfileResponse, AuthenticatedUser } from './auth.models';

const apiBaseUrl = 'http://localhost:8080';
const profile: AuthenticatedUser = {
  id: 'user-id',
  name: 'Taylor User',
  email: 'taylor@example.com',
  role: 'ORGANIZATION_ADMIN',
  tenant_id: 'tenant-id',
  organization_name: 'Example Organization',
};
const authResponse: AuthResponse = {
  access_token: 'test-access-token',
  token_type: 'Bearer',
  expires_in: 900,
  user: profile,
};

@Component({ selector: 'app-test-login-page', standalone: true, template: '<p>Sign in</p>' })
class TestLoginPageComponent {}

describe('AuthService and AuthProfileService', () => {
  let auth: AuthService;
  let profileService: AuthProfileService;
  let http: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(withInterceptors([authInterceptor])),
        provideHttpClientTesting(),
        provideRouter([{ path: 'login', component: TestLoginPageComponent }]),
        { provide: API_BASE_URL, useValue: apiBaseUrl },
      ],
    });

    auth = TestBed.inject(AuthService);
    profileService = TestBed.inject(AuthProfileService);
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('logs in using the backend identity and keeps the returned token in memory', () => {
    let response: AuthResponse | undefined;
    auth.login({ email: profile.email, password: 'valid-password' }).subscribe((value) => (response = value));

    const request = http.expectOne(`${apiBaseUrl}/api/v1/auth/login`);
    expect(request.request.method).toBe('POST');
    expect(request.request.body).toEqual({ email: profile.email, password: 'valid-password' });
    expect(request.request.headers.has('Authorization')).toBe(false);

    request.flush(authResponse);

    expect(response).toEqual(authResponse);
    expect(auth.accessToken()).toBe(authResponse.access_token);
    expect(auth.currentUser()).toEqual(profile);
    expect(auth.isAuthenticated()).toBe(true);
  });

  it('registers only the organization and initial-admin fields without authenticating the response user', () => {
    const registration = {
      organization_name: 'Example Organization',
      admin_name: 'Taylor User',
      email: profile.email,
      password: 'long-enough-password',
    };
    const response: AuthenticatedProfileResponse = { user: profile };

    auth.register(registration).subscribe();

    const request = http.expectOne(`${apiBaseUrl}/api/v1/auth/register`);
    expect(request.request.method).toBe('POST');
    expect(request.request.body).toEqual(registration);
    expect(request.request.headers.has('Authorization')).toBe(false);
    request.flush(response);

    expect(auth.isAuthenticated()).toBe(false);
    expect(auth.accessToken()).toBeNull();
  });

  it('changes the authenticated user password through the protected endpoint', () => {
    auth.login({ email: profile.email, password: 'valid-password' }).subscribe();
    http.expectOne(`${apiBaseUrl}/api/v1/auth/login`).flush(authResponse);

    let completed = false;
    auth
      .changePassword({
        current_password: 'valid-password',
        new_password: 'new-valid-password',
      })
      .subscribe(() => (completed = true));

    const request = http.expectOne(`${apiBaseUrl}/api/v1/auth/password`);
    expect(request.request.method).toBe('PATCH');
    expect(request.request.body).toEqual({
      current_password: 'valid-password',
      new_password: 'new-valid-password',
    });
    expect(request.request.headers.get('Authorization')).toBe(`Bearer ${authResponse.access_token}`);
    request.flush(null, { status: 204, statusText: 'No Content' });

    expect(completed).toBe(true);
    expect(auth.isAuthenticated()).toBe(true);
  });

  it('revokes the server session and clears the local session on logout', () => {
    auth.login({ email: profile.email, password: 'valid-password' }).subscribe();
    http.expectOne(`${apiBaseUrl}/api/v1/auth/login`).flush(authResponse);

    let completed = false;
    auth.logout().subscribe(() => (completed = true));

    const request = http.expectOne(`${apiBaseUrl}/api/v1/auth/logout`);
    expect(request.request.method).toBe('POST');
    expect(request.request.headers.get('Authorization')).toBe(`Bearer ${authResponse.access_token}`);
    request.flush(null, { status: 204, statusText: 'No Content' });

    expect(completed).toBe(true);
    expect(auth.isAuthenticated()).toBe(false);
    expect(auth.accessToken()).toBeNull();
    expect(auth.currentUser()).toBeNull();
  });

  it('clears local credentials if the server cannot confirm logout', () => {
    auth.login({ email: profile.email, password: 'valid-password' }).subscribe();
    http.expectOne(`${apiBaseUrl}/api/v1/auth/login`).flush(authResponse);

    let logoutFailed = false;
    auth.logout().subscribe({ error: () => (logoutFailed = true) });
    http
      .expectOne(`${apiBaseUrl}/api/v1/auth/logout`)
      .flush(
        { error: { code: 'internal_error', message: 'Unexpected error.' } },
        { status: 500, statusText: 'Internal Server Error' },
      );

    expect(logoutFailed).toBe(true);
    expect(auth.isAuthenticated()).toBe(false);
    expect(auth.accessToken()).toBeNull();
  });

  it('loads the authenticated profile from the backend and refreshes the current user state', () => {
    auth.login({ email: profile.email, password: 'valid-password' }).subscribe();
    http.expectOne(`${apiBaseUrl}/api/v1/auth/login`).flush(authResponse);

    let result: AuthenticatedUser | undefined;
    profileService.getCurrentProfile().subscribe((user) => (result = user));

    const request = http.expectOne(`${apiBaseUrl}/api/v1/auth/me`);
    expect(request.request.method).toBe('GET');
    expect(request.request.headers.get('Authorization')).toBe(`Bearer ${authResponse.access_token}`);

    const updatedProfile = { ...profile, name: 'Updated Name' };
    request.flush({ user: updatedProfile });

    expect(result).toEqual(updatedProfile);
    expect(auth.currentUser()).toEqual(updatedProfile);
  });

  it('clears an expired session and redirects to sign in after a protected request returns 401', async () => {
    auth.login({ email: profile.email, password: 'valid-password' }).subscribe();
    http.expectOne(`${apiBaseUrl}/api/v1/auth/login`).flush(authResponse);

    const router = TestBed.inject(Router);
    const redirected = firstValueFrom(
      router.events.pipe(
        filter(
          (event): event is NavigationEnd =>
            event instanceof NavigationEnd && event.urlAfterRedirects === '/login?session=expired',
        ),
        take(1),
      ),
    );
    let requestFailed = false;
    profileService.getCurrentProfile().subscribe({ error: () => (requestFailed = true) });

    http
      .expectOne(`${apiBaseUrl}/api/v1/auth/me`)
      .flush(
        { error: { code: 'unauthorized', message: 'Authentication required.' } },
        { status: 401, statusText: 'Unauthorized' },
      );

    await redirected;
    expect(requestFailed).toBe(true);
    expect(auth.isAuthenticated()).toBe(false);
    expect(auth.accessToken()).toBeNull();
    expect(router.url).toBe('/login?session=expired');
  });
});
