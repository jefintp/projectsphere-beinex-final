# ProjectSphere end-to-end tests

The Playwright tests cover one complete organization/task/comment workflow and one cross-tenant API security workflow.

Prerequisites:

1. A migrated PostgreSQL database.
2. Backend API running at `http://127.0.0.1:8080` (or set `PROJECTSPHERE_E2E_API_URL`).
3. Angular frontend running at `http://127.0.0.1:4200` (or set `PROJECTSPHERE_E2E_FRONTEND_URL`).

Install the browser:

```powershell
npx playwright install chromium
```

Run:

```powershell
npm run test:e2e
```

The Playwright configuration starts Angular when no server is already running. Backend and PostgreSQL setup are not started automatically.
