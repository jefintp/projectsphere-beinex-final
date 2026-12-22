import { computed, inject, Injectable, signal } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable, finalize, of, tap } from 'rxjs';
import { API_BASE_URL } from '../api/api-base-url';
import type {
  AuthResponse,
  AuthenticatedProfileResponse,
  AuthenticatedUser,
  ChangePasswordRequest,
  LoginRequest,
  RegistrationRequest,
} from './auth.models';

@Injectable({ providedIn: 'root' })
export class AuthService {
  private readonly http = inject(HttpClient);
  private readonly apiBaseUrl = inject(API_BASE_URL).replace(/\/+$/, '');
  private readonly tokenState = signal<string | null>(null);
  private readonly userState = signal<AuthenticatedUser | null>(null);

  readonly accessToken = this.tokenState.asReadonly();
  readonly currentUser = this.userState.asReadonly();
  readonly isAuthenticated = computed(() => this.tokenState() !== null && this.userState() !== null);

  login(credentials: LoginRequest): Observable<AuthResponse> {
    return this.http
      .post<AuthResponse>(`${this.apiBaseUrl}/api/v1/auth/login`, credentials)
      .pipe(tap((response) => this.setSession(response)));
  }

  register(request: RegistrationRequest): Observable<AuthenticatedProfileResponse> {
    return this.http.post<AuthenticatedProfileResponse>(`${this.apiBaseUrl}/api/v1/auth/register`, request);
  }

  changePassword(request: ChangePasswordRequest): Observable<void> {
    return this.http.patch<void>(`${this.apiBaseUrl}/api/v1/auth/password`, request);
  }

  logout(): Observable<void> {
    if (!this.tokenState()) {
      this.clearSession();
      return of(void 0);
    }

    return this.http
      .post<void>(`${this.apiBaseUrl}/api/v1/auth/logout`, null)
      .pipe(finalize(() => this.clearSession()));
  }

  updateAuthenticatedUser(user: AuthenticatedUser): void {
    if (this.tokenState()) {
      this.userState.set(user);
    }
  }

  clearSession(): void {
    this.tokenState.set(null);
    this.userState.set(null);
  }

  private setSession(response: AuthResponse): void {
    this.tokenState.set(response.access_token);
    this.userState.set(response.user);
  }
}
