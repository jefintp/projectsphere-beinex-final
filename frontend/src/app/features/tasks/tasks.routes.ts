import { Routes } from '@angular/router';
import { roleGuard } from '../../core/guards/auth.guard';
import type { UserRole } from '../../core/auth/auth.models';

const taskManagers: UserRole[] = ['ORGANIZATION_ADMIN', 'PROJECT_MANAGER'];

export const TASKS_ROUTES: Routes = [
  {
    path: 'new',
    canActivate: [roleGuard],
    data: { roles: taskManagers },
    loadComponent: () =>
      import('./pages/task-form-page/task-form-page.component').then((component) => component.TaskFormPageComponent),
  },
  {
    path: ':taskId/edit',
    canActivate: [roleGuard],
    data: { roles: taskManagers },
    loadComponent: () =>
      import('./pages/task-form-page/task-form-page.component').then((component) => component.TaskFormPageComponent),
  },
  {
    path: ':taskId',
    loadComponent: () =>
      import('./pages/task-detail-page/task-detail-page.component').then(
        (component) => component.TaskDetailPageComponent,
      ),
  },
  {
    path: '',
    loadComponent: () =>
      import('./pages/tasks-page/tasks-page.component').then((component) => component.TasksPageComponent),
  },
];
