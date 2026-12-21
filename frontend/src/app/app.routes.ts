import type { Routes } from '@angular/router';
import { authGuard, publicOnlyGuard, roleGuard } from './core/guards/auth.guard';
import type { UserRole } from './core/auth/auth.models';

const tenantRoles: UserRole[] = ['ORGANIZATION_ADMIN', 'PROJECT_MANAGER', 'TEAM_MEMBER'];
const allRoles: UserRole[] = ['SUPER_ADMIN', ...tenantRoles];

export const routes: Routes = [
  {
    path: 'login',
    canActivate: [publicOnlyGuard],
    loadChildren: () => import('./features/auth/auth.routes').then((route) => route.AUTH_ROUTES),
  },
  {
    path: '',
    canActivate: [authGuard],
    loadComponent: () =>
      import('./layouts/app-shell/app-shell.component').then((component) => component.AppShellComponent),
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
        path: 'admin',
        canActivate: [roleGuard],
        data: { roles: ['SUPER_ADMIN'] satisfies UserRole[] },
        loadChildren: () => import('./features/admin/admin.routes').then((route) => route.ADMIN_ROUTES),
      },
    ],
  },
  { path: '**', redirectTo: '' },
];
