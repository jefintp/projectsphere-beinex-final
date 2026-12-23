import { Routes } from '@angular/router';

export const ORGANIZATION_ROUTES: Routes = [
  {
    path: '',
    pathMatch: 'full',
    loadComponent: () =>
      import('./pages/organization-page/organization-page.component').then(
        (component) => component.OrganizationPageComponent,
      ),
  },
  {
    path: 'logs',
    loadComponent: () =>
      import('./pages/organization-logs-page/organization-logs-page.component').then(
        (component) => component.OrganizationLogsPageComponent,
      ),
  },
];
