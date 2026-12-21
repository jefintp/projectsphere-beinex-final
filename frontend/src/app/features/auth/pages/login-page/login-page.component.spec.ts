import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { Component } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter, Router } from '@angular/router';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { API_BASE_URL } from '../../../../core/api/api-base-url';
import { authInterceptor } from '../../../../core/interceptors/auth.interceptor';
import { AuthService } from '../../../../core/auth/auth.service';
import { LoginPageComponent } from './login-page.component';
import type { AuthResponse } from '../../../../core/auth/auth.models';

@Component({ selector: 'app-test-dashboard', standalone: true, template: '<p>Dashboard</p>' })
class TestDashboardComponent {}

describe('LoginPageComponent', () => {
  let http: HttpTestingController;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [LoginPageComponent, TestDashboardComponent],
      providers: [
        provideHttpClient(withInterceptors([authInterceptor])),
        provideHttpClientTesting(),
        provideRouter([{ path: 'dashboard', component: TestDashboardComponent }]),
        { provide: API_BASE_URL, useValue: 'http://localhost:8080' },
      ],
    }).compileComponents();
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('requires an email and password before submitting', () => {
    const fixture = TestBed.createComponent(LoginPageComponent);
    fixture.detectChanges();

    fixture.nativeElement.querySelector('form').dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    fixture.detectChanges();

    expect(fixture.nativeElement.querySelector('#email-error')).not.toBeNull();
    expect(fixture.nativeElement.querySelector('#password-error')).not.toBeNull();
    http.expectNone('http://localhost:8080/api/v1/auth/login');
  });

  it('rejects an incorrectly formatted email address', () => {
    const fixture = TestBed.createComponent(LoginPageComponent);
    fixture.detectChanges();
    enterValue(fixture.nativeElement, '#email', 'not-an-email');
    enterValue(fixture.nativeElement, '#password', 'correct-password');
    fixture.nativeElement.querySelector('form').dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    fixture.detectChanges();

    expect(fixture.nativeElement.querySelector('#email-error')?.textContent).toContain('valid email');
    http.expectNone('http://localhost:8080/api/v1/auth/login');
  });

  it('sends valid credentials and navigates to the dashboard after successful login', async () => {
    const fixture = TestBed.createComponent(LoginPageComponent);
    fixture.detectChanges();
    enterValue(fixture.nativeElement, '#email', 'admin@example.com');
    enterValue(fixture.nativeElement, '#password', 'correct-password');
    fixture.nativeElement.querySelector('form').dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    fixture.detectChanges();

    const request = http.expectOne('http://localhost:8080/api/v1/auth/login');
    expect(request.request.body).toEqual({ email: 'admin@example.com', password: 'correct-password' });
    expect((fixture.nativeElement.querySelector('app-button button') as HTMLButtonElement).disabled).toBe(true);
    const response: AuthResponse = {
      access_token: 'memory-only-token',
      token_type: 'Bearer',
      expires_in: 900,
      user: {
        id: 'admin-id',
        name: 'Organization Admin',
        email: 'admin@example.com',
        role: 'ORGANIZATION_ADMIN',
        tenant_id: 'tenant-id',
      },
    };
    request.flush(response);

    await fixture.whenStable();
    expect(TestBed.inject(Router).url).toBe('/dashboard');
    expect(TestBed.inject(AuthService).currentUser()?.role).toBe('ORGANIZATION_ADMIN');
  });
});

function enterValue(element: HTMLElement, selector: string, value: string): void {
  const input = element.querySelector<HTMLInputElement>(selector);
  if (!input) {
    throw new Error(`Missing input ${selector}`);
  }
  input.value = value;
  input.dispatchEvent(new Event('input', { bubbles: true }));
}
