import { HttpClient } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { map, Observable, tap } from 'rxjs';
import { API_BASE_URL } from '../api/api-base-url';
import { AuthService } from './auth.service';
import type { AuthenticatedProfileResponse, AuthenticatedUser } from './auth.models';

@Injectable({ providedIn: 'root' })
export class AuthProfileService {
  private readonly http = inject(HttpClient);
  private readonly auth = inject(AuthService);
  private readonly apiBaseUrl = inject(API_BASE_URL).replace(/\/+$/, '');

  getCurrentProfile(): Observable<AuthenticatedUser> {
    return this.http.get<AuthenticatedProfileResponse>(`${this.apiBaseUrl}/api/v1/auth/me`).pipe(
      map((response) => response.user),
      tap((user) => this.auth.updateAuthenticatedUser(user)),
    );
  }
}
