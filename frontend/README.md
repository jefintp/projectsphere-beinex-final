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
    auth/                Typed auth models, session/API service, and profile service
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
    auth/                Login and organization-registration routes/forms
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

The login form calls `POST /api/v1/auth/login`. The registration form calls `POST /api/v1/auth/register` with the
backend DTO fields only; password confirmation is client-side validation and is not sent. Registration does not
automatically sign in because the backend returns a profile, not an access token.

The profile service calls `GET /api/v1/auth/me`, and logout calls `POST /api/v1/auth/logout`. Role and organization
identity come from the backend response; there are no client-side role or tenant selectors. The functional
interceptor attaches the bearer token only to protected backend `/api/` requests and clears the local session and
redirects to sign-in when a protected request returns 401. A 403 does not clear the session and is presented as an
authorization error.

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
