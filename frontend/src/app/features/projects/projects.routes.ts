import { Routes } from '@angular/router';
import { roleGuard } from '../../core/guards/auth.guard';
import type { UserRole } from '../../core/auth/auth.models';

const projectManagers: UserRole[] = ['ORGANIZATION_ADMIN', 'PROJECT_MANAGER'];

export const PROJECTS_ROUTES: Routes = [
  {
    path: 'new',
    canActivate: [roleGuard],
    data: { roles: projectManagers },
    loadComponent: () =>
      import('./pages/project-form-page/project-form-page.component').then(
        (component) => component.ProjectFormPageComponent,
      ),
  },
  {
    path: ':projectId/edit',
    canActivate: [roleGuard],
    data: { roles: projectManagers },
    loadComponent: () =>
      import('./pages/project-form-page/project-form-page.component').then(
        (component) => component.ProjectFormPageComponent,
      ),
  },
  {
    path: ':projectId',
    loadComponent: () =>
      import('./pages/project-detail-page/project-detail-page.component').then(
        (component) => component.ProjectDetailPageComponent,
      ),
  },
  {
    path: '',
    loadComponent: () =>
      import('./pages/projects-page/projects-page.component').then((component) => component.ProjectsPageComponent),
  },
];
