import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { API_BASE_URL } from '../../../../core/api/api-base-url';
import { AuthService } from '../../../../core/auth/auth.service';
import { authInterceptor } from '../../../../core/interceptors/auth.interceptor';
import { RegistrationPageComponent } from './registration-page.component';

describe('RegistrationPageComponent', () => {
  let http: HttpTestingController;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [RegistrationPageComponent],
      providers: [
        provideHttpClient(withInterceptors([authInterceptor])),
        provideHttpClientTesting(),
        provideRouter([]),
        { provide: API_BASE_URL, useValue: 'http://localhost:8080' },
      ],
    }).compileComponents();
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('blocks registration when required fields are missing', () => {
    const fixture = TestBed.createComponent(RegistrationPageComponent);
    fixture.detectChanges();

    fixture.nativeElement.querySelector('form').dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    fixture.detectChanges();

    expect(fixture.nativeElement.querySelector('#organizationName-error')).not.toBeNull();
    expect(fixture.nativeElement.querySelector('#password-error')).not.toBeNull();
    http.expectNone('http://localhost:8080/api/v1/auth/register');
  });

  it('rejects mismatched passwords without sending a registration request', () => {
    const fixture = TestBed.createComponent(RegistrationPageComponent);
    fixture.detectChanges();
    enterValue(fixture.nativeElement, '#organizationName', 'Example Organization');
    enterValue(fixture.nativeElement, '#adminName', 'Taylor Admin');
    enterValue(fixture.nativeElement, '#email', 'admin@example.com');
    enterValue(fixture.nativeElement, '#password', 'correct-password');
    enterValue(fixture.nativeElement, '#passwordConfirmation', 'different-password');
    fixture.nativeElement.querySelector('form').dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    fixture.detectChanges();

    expect(fixture.nativeElement.querySelector('#passwordConfirmation-error')?.textContent).toContain(
      'Passwords do not match',
    );
    http.expectNone('http://localhost:8080/api/v1/auth/register');
  });

  it('registers only backend-supported fields and presents the success state', () => {
    const fixture = TestBed.createComponent(RegistrationPageComponent);
    fixture.detectChanges();
    enterValue(fixture.nativeElement, '#organizationName', 'Example Organization');
    enterValue(fixture.nativeElement, '#adminName', 'Taylor Admin');
    enterValue(fixture.nativeElement, '#email', 'admin@example.com');
    enterValue(fixture.nativeElement, '#password', 'correct-password');
    enterValue(fixture.nativeElement, '#passwordConfirmation', 'correct-password');
    fixture.nativeElement.querySelector('form').dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    fixture.detectChanges();

    const request = http.expectOne('http://localhost:8080/api/v1/auth/register');
    expect(request.request.method).toBe('POST');
    expect(request.request.body).toEqual({
      organization_name: 'Example Organization',
      admin_name: 'Taylor Admin',
      email: 'admin@example.com',
      password: 'correct-password',
    });
    request.flush(
      {
        user: {
          id: 'admin-id',
          name: 'Taylor Admin',
          email: 'admin@example.com',
          role: 'ORGANIZATION_ADMIN',
          tenant_id: 'tenant-id',
        },
      },
      { status: 201, statusText: 'Created' },
    );
    fixture.detectChanges();

    expect(fixture.nativeElement.textContent).toContain('Your organization is ready');
    expect(TestBed.inject(AuthService).isAuthenticated()).toBe(false);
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
