import type { Routes } from '@angular/router';

export const USERS_ROUTES: Routes = [
  {
    path: '',
    loadComponent: () =>
      import('./pages/users-page/users-page.component').then((component) => component.UsersPageComponent),
  },
];
