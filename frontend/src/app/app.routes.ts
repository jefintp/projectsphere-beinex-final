import type { Routes } from '@angular/router';
import { authGuard, publicOnlyGuard, roleGuard } from './core/guards/auth.guard';
import type { UserRole } from './core/auth/auth.models';

const tenantRoles: UserRole[] = ['ORGANIZATION_ADMIN', 'PROJECT_MANAGER', 'TEAM_MEMBER'];
const allRoles: UserRole[] = ['SUPER_ADMIN', ...tenantRoles];

export const routes: Routes = [
  {
    path: '',
    pathMatch: 'full',
    canActivate: [publicOnlyGuard],
    loadComponent: () =>
      import('./features/home/pages/home-page/home-page.component').then((component) => component.HomePageComponent),
  },
  {
    path: 'login',
    canActivate: [publicOnlyGuard],
    loadComponent: () =>
      import('./layouts/auth-layout/auth-layout.component').then((component) => component.AuthLayoutComponent),
    children: [
      {
        path: '',
        loadChildren: () => import('./features/auth/auth.routes').then((route) => route.AUTH_ROUTES),
      },
    ],
  },
  {
    path: 'register',
    canActivate: [publicOnlyGuard],
    loadComponent: () =>
      import('./layouts/auth-layout/auth-layout.component').then((component) => component.AuthLayoutComponent),
    children: [
      {
        path: '',
        loadComponent: () =>
          import('./features/auth/pages/registration-page/registration-page.component').then(
            (component) => component.RegistrationPageComponent,
          ),
      },
    ],
  },
  {
    path: '',
    canActivate: [authGuard],
    loadComponent: () =>
      import('./layouts/dashboard-layout/dashboard-layout.component').then(
        (component) => component.DashboardLayoutComponent,
      ),
    children: [
      { path: '', pathMatch: 'full', redirectTo: 'dashboard' },
      {
        path: 'dashboard',
        canActivate: [roleGuard],
        data: { roles: allRoles },
        loadChildren: () => import('./features/dashboard/dashboard.routes').then((route) => route.DASHBOARD_ROUTES),
      },
      {
        path: 'projects',
        canActivate: [roleGuard],
        data: { roles: tenantRoles },
        loadChildren: () => import('./features/projects/projects.routes').then((route) => route.PROJECTS_ROUTES),
      },
      {
        path: 'tasks',
        canActivate: [roleGuard],
        data: { roles: tenantRoles },
        loadChildren: () => import('./features/tasks/tasks.routes').then((route) => route.TASKS_ROUTES),
      },
      {
        path: 'organization',
        canActivate: [roleGuard],
        data: { roles: ['ORGANIZATION_ADMIN'] satisfies UserRole[] },
        loadChildren: () =>
          import('./features/organization/organization.routes').then((route) => route.ORGANIZATION_ROUTES),
      },
      {
        path: 'users',
        canActivate: [roleGuard],
        data: { roles: ['ORGANIZATION_ADMIN'] satisfies UserRole[] },
        loadChildren: () => import('./features/users/users.routes').then((route) => route.USERS_ROUTES),
      },
      {
        path: 'notifications',
        canActivate: [roleGuard],
        data: { roles: tenantRoles },
        loadChildren: () =>
          import('./features/notifications/notifications.routes').then((route) => route.NOTIFICATIONS_ROUTES),
      },
      {
        path: 'account/password',
        canActivate: [roleGuard],
        data: { roles: allRoles },
        loadComponent: () =>
          import('./features/account/pages/change-password-page/change-password-page.component').then(
            (component) => component.ChangePasswordPageComponent,
          ),
      },
      {
        path: 'admin',
        canActivate: [roleGuard],
        data: { roles: ['SUPER_ADMIN'] satisfies UserRole[] },
        loadChildren: () => import('./features/admin/admin.routes').then((route) => route.ADMIN_ROUTES),
      },
    ],
  },
  { path: '**', redirectTo: '' },
];
