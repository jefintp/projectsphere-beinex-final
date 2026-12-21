import { HttpErrorResponse } from '@angular/common/http';
import { describe, expect, it } from 'vitest';
import { getApiErrorMessage } from './api-error-message';

describe('getApiErrorMessage', () => {
  it('uses the caller-provided message for an authentication failure', () => {
    const error = new HttpErrorResponse({ status: 401 });

    expect(getApiErrorMessage(error, { unauthorizedMessage: 'Email or password is incorrect.' })).toBe(
      'Email or password is incorrect.',
    );
  });

  it('handles forbidden responses separately from authentication failures', () => {
    const error = new HttpErrorResponse({ status: 403 });

    expect(getApiErrorMessage(error)).toBe('You do not have permission to access this resource.');
  });

  it('uses safe API validation messages from the backend contract', () => {
    const error = new HttpErrorResponse({
      status: 400,
      error: { error: { code: 'invalid_request', message: 'Email is required.' } },
    });

    expect(getApiErrorMessage(error)).toBe('Email is required.');
  });
});
