# ProjectSphere frontend

Angular 22 standalone application using TypeScript strict mode, SCSS, feature-based folders, and lazy-loaded routes.

## Local development

```powershell
npm install
npm start
```

The development server runs at `http://localhost:4200`. The API base URL is configured in
[`src/environments/environment.ts`](src/environments/environment.ts) and defaults to `http://localhost:8080`.
The backend must allow the frontend origin through its CORS configuration.

## Project structure

```text
src/app/
  core/
    api/                 API base URL token
    auth/                Typed auth models and session/API service
    guards/              Authentication and role navigation guards
    interceptors/        Functional bearer-token interceptor
  shared/
    components/atoms/    Reusable button
    components/molecules/Reusable reactive form field
    models/              Shared API error contract
    utils/               Safe API error presentation
  layouts/
    auth-layout/         Public authentication shell
    dashboard-layout/    Responsive authenticated shell and role-filtered navigation
  features/
    admin/               Platform administration route scaffold
    auth/                Login route and reactive form
    dashboard/           Dashboard route scaffold
    organization/        Organization route scaffold
    projects/            Projects route scaffold
    tasks/               Tasks route scaffold
    users/               User management route scaffold
    notifications/       Notifications route scaffold
  app.config.ts
  app.routes.ts
```

Feature routes are lazy-loaded. The guards and navigation improve the user experience only; backend authorization
remains authoritative. Super Admin navigation does not include tenant projects or tasks.

The development environment points to `http://localhost:8080`. Production builds use a relative API URL and expect
the deployed frontend origin to reverse-proxy `/api/` requests to the backend.

## Authentication foundation

The login form calls the implemented `POST /api/v1/auth/login` endpoint. Role and organization identity are taken
from the backend response; there are no client-side role or tenant selectors. The functional interceptor attaches
the bearer token only to backend `/api/` requests and clears the local session when a protected API request returns 401.

The access token is kept in memory only rather than browser storage. This avoids persisting the bearer token, but a
page refresh ends the local session and requires the user to sign in again. The backend remains responsible for
validating tokens and enforcing role and tenant access on every protected operation.

## Quality checks

```powershell
npm run build
npm test -- --watch=false
npm run lint
npm run format:check
```
