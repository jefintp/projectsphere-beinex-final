import { inject } from '@angular/core';
import { Router } from '@angular/router';
import { AuthService } from '../auth/auth.service';
import type { CanActivateFn } from '@angular/router';
import type { UserRole } from '../auth/auth.models';

export const authGuard: CanActivateFn = () => {
  const auth = inject(AuthService);
  const router = inject(Router);

  return auth.isAuthenticated() ? true : router.createUrlTree(['/login']);
};

export const publicOnlyGuard: CanActivateFn = () => {
  const auth = inject(AuthService);
  const router = inject(Router);

  return auth.isAuthenticated() ? router.createUrlTree(['/dashboard']) : true;
};

export const roleGuard: CanActivateFn = (route) => {
  const auth = inject(AuthService);
  const router = inject(Router);

  if (!auth.isAuthenticated()) {
    return router.createUrlTree(['/login']);
  }

  const role = auth.currentUser()?.role;
  const allowedRoles: unknown = route.data['roles'];
  const permitted =
    role !== undefined &&
    Array.isArray(allowedRoles) &&
    allowedRoles.some((allowedRole: unknown) => isUserRole(allowedRole) && allowedRole === role);

  return permitted ? true : router.createUrlTree(['/dashboard']);
};

export function isUserRole(value: unknown): value is UserRole {
  return (
    value === 'SUPER_ADMIN' || value === 'ORGANIZATION_ADMIN' || value === 'PROJECT_MANAGER' || value === 'TEAM_MEMBER'
  );
}
