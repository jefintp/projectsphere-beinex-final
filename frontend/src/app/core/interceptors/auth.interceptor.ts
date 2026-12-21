import { HttpErrorResponse } from '@angular/common/http';
import { inject } from '@angular/core';
import { catchError, throwError } from 'rxjs';
import { API_BASE_URL } from '../api/api-base-url';
import { AuthService } from '../auth/auth.service';
import type { HttpInterceptorFn } from '@angular/common/http';

export const authInterceptor: HttpInterceptorFn = (request, next) => {
  const auth = inject(AuthService);
  const apiBaseUrl = inject(API_BASE_URL).replace(/\/+$/, '');
  const isBackendApiRequest = request.url.startsWith(`${apiBaseUrl}/api/`);
  const token = isBackendApiRequest ? auth.accessToken() : null;
  const authenticatedRequest = token ? request.clone({ setHeaders: { Authorization: `Bearer ${token}` } }) : request;

  return next(authenticatedRequest).pipe(
    catchError((error: unknown) => {
      if (error instanceof HttpErrorResponse && error.status === 401 && !request.url.endsWith('/api/v1/auth/login')) {
        auth.clearSession();
      }

      return throwError(() => error);
    }),
  );
};
