import { HttpErrorResponse } from '@angular/common/http';
import { isApiErrorResponse } from '../models/api-error.model';

interface ApiErrorMessageOptions {
  unauthorizedMessage?: string;
}

export function getApiErrorMessage(error: unknown, options: ApiErrorMessageOptions = {}): string {
  if (!(error instanceof HttpErrorResponse)) {
    return 'An unexpected error occurred. Please try again.';
  }

  if (error.status === 0) {
    return 'Could not reach the ProjectSphere API. Check your connection and try again.';
  }

  if (error.status === 401) {
    return options.unauthorizedMessage ?? 'Your session has expired. Sign in again.';
  }

  if (error.status === 403) {
    return 'You do not have permission to access this resource.';
  }

  if (error.status >= 500) {
    return 'The service is temporarily unavailable. Please try again.';
  }

  if (isApiErrorResponse(error.error)) {
    return error.error.error.message;
  }

  return 'The request could not be completed. Check your details and try again.';
}
