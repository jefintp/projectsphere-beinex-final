import { Routes } from '@angular/router';

export const ADMIN_ROUTES: Routes = [
  {
    path: '',
    pathMatch: 'full',
    loadComponent: () =>
      import('./pages/admin-page/admin-page.component').then((component) => component.AdminPageComponent),
  },
  {
    path: 'audit-logs',
    loadComponent: () =>
      import('./pages/platform-audit-page/platform-audit-page.component').then(
        (component) => component.PlatformAuditPageComponent,
      ),
  },
];
