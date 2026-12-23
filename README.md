# ProjectSphere

ProjectSphere is a multi-tenant project management SaaS application for organizations managing projects, project
members, tasks, comments, attachments, notifications, audit activity, and tenant status.

## Technology stack

- Frontend: Angular 22, TypeScript, SCSS
- Backend: Go, Gin
- ORM: Ent
- Database: PostgreSQL
- Authentication: signed, expiring JWTs
- Authorization: backend role and resource checks
- Containers: Docker and Docker Compose
- CI: GitHub Actions

## Prerequisites

- Go 1.26.x for the backend.
- Node.js 22.19 or newer and npm 11.6.0 for the frontend and Lighthouse audit.
- PostgreSQL 16 for a host-run backend, or Docker Engine/Desktop with Docker Compose v2 to run the full stack.
- PowerShell for the commands shown in this guide.

## Architecture overview

ProjectSphere uses a shared PostgreSQL database and shared tables. Tenant-owned records carry `tenant_id`, and the
backend derives tenant context from the authenticated server-side identity. Frontend tenant or role values are not trusted
authorization data.

The backend follows a handler/service/repository/DTO structure:

- Handlers parse HTTP input and map responses/errors.
- Services enforce role and business rules.
- Repositories perform Ent/PostgreSQL operations and tenant scoping.
- Middleware validates JWT authentication and route roles.
- Ent schemas are the source of truth for the data model.

The Angular application uses standalone components, feature-based lazy routes, services, typed models, signals/RxJS,
Reactive Forms, and a bearer-token interceptor.

See [System architecture](docs/ARCHITECTURE.md) and [ER diagram](docs/ER_DIAGRAM.md).

## Features

- Organization registration and login
- Organization profiles and organization-user management
- Super Admin organization listing, status display, activation, and deactivation
- Role-aware navigation and dashboards
- Project CRUD/archive flows and project membership management
- Task CRUD, assignment, status transitions, search/filter/sort/pagination
- Task comments
- Task attachment upload/list/download using local storage
- Database-backed notifications and unread counts
- Tenant and platform audit-log APIs/screens
- Docker Compose startup with PostgreSQL, migration, backend, and frontend services

## Screenshots and demo

Screenshots are grouped by role. Expand a section to browse its images.

<details>
<summary>Public screens</summary>

![ProjectSphere home page](Screenshots%20%26%20Demo/Screenshots/home.png)
![Login page](Screenshots%20%26%20Demo/Screenshots/login.jpg)
![Registration page](Screenshots%20%26%20Demo/Screenshots/register.jpg)

</details>

<details>
<summary>Organization Admin</summary>

![Organization Admin dashboard](Screenshots%20%26%20Demo/Screenshots/Organization%20Admin/dashboard_orgadmin.png)
![Organization profile](Screenshots%20%26%20Demo/Screenshots/Organization%20Admin/organization_orgadmin.jpg)
![Organization audit logs](Screenshots%20%26%20Demo/Screenshots/Organization%20Admin/organizationlogs_orgadmin.jpg)
![Password reset](Screenshots%20%26%20Demo/Screenshots/Organization%20Admin/password_reset_orgadmin.jpg)
![Organization projects](Screenshots%20%26%20Demo/Screenshots/Organization%20Admin/project_orgadmin.jpg)
![Organization tasks](Screenshots%20%26%20Demo/Screenshots/Organization%20Admin/task_orgadmin.jpg)
![Task details](Screenshots%20%26%20Demo/Screenshots/Organization%20Admin/taskdetails_orgadmin.jpg)
![Organization users](Screenshots%20%26%20Demo/Screenshots/Organization%20Admin/users_orgadmin.jpg)

</details>

<details>
<summary>Project Manager</summary>

![Project Manager dashboard](Screenshots%20%26%20Demo/Screenshots/Project%20Manager/dashboard_projectmanager.jpg)
![Project Manager notifications](Screenshots%20%26%20Demo/Screenshots/Project%20Manager/notification_projectmanager.jpg)
![Project details](Screenshots%20%26%20Demo/Screenshots/Project%20Manager/projectdetails_projectmanager.png)
![Project Manager projects](Screenshots%20%26%20Demo/Screenshots/Project%20Manager/projects_projectmanager.jpg)
![Project Manager tasks](Screenshots%20%26%20Demo/Screenshots/Project%20Manager/tasks_projectmanager.jpg)

</details>

<details>
<summary>Super Admin</summary>

![Super Admin panel](Screenshots%20%26%20Demo/Screenshots/SuperAdmin/adminpanel_superadmin.jpg)
![Super Admin audit logs](Screenshots%20%26%20Demo/Screenshots/SuperAdmin/auditlog_superadmin.jpg)
![Super Admin dashboard](Screenshots%20%26%20Demo/Screenshots/SuperAdmin/dashboard_superadmin.jpg)

</details>

<details>
<summary>Team Member</summary>

![Team Member dashboard](Screenshots%20%26%20Demo/Screenshots/Team%20Member/dashboard_member.jpg)
![Team Member notifications](Screenshots%20%26%20Demo/Screenshots/Team%20Member/notification_memeber.jpg)
![Team Member project details](Screenshots%20%26%20Demo/Screenshots/Team%20Member/projectdetails_member.png)
![Team Member projects](Screenshots%20%26%20Demo/Screenshots/Team%20Member/projects_member.jpg)
![Team Member task details](Screenshots%20%26%20Demo/Screenshots/Team%20Member/taskdetails_member.png)
![Team Member tasks](Screenshots%20%26%20Demo/Screenshots/Team%20Member/tasks_member.jpg)

</details>

**Demo video:** [ProjectSphere.mp4](https://beinexmicrosoft-my.sharepoint.com/:v:/g/personal/jefin_philip_aurex_ai/IQD5wmIDTAaZRr_Iqp1M23woAeAc9yP78NFlfTjtxqVwDjw?nav=eyJyZWZlcnJhbEluZm8iOnsicmVmZXJyYWxBcHAiOiJPbmVEcml2ZUZvckJ1c2luZXNzIiwicmVmZXJyYWxBcHBQbGF0Zm9ybSI6IldlYiIsInJlZmVycmFsTW9kZSI6InZpZXciLCJyZWZlcnJhbFZpZXciOiJNeUZpbGVzTGlua0NvcHkifX0&e=u3BhQ5).

## Roles and permissions

- `SUPER_ADMIN`: platform organization administration and platform audit access. It does not receive implicit access to
  tenant project/task data.
- `ORGANIZATION_ADMIN`: organization profile, users, tenant audit logs, and organization projects/tasks according to
  implemented tenant routes.
- `PROJECT_MANAGER`: permitted project/project-member/task workflows.
- `TEAM_MEMBER`: permitted project visibility, assigned-task views/status updates/comments/attachments.

Backend middleware and object/resource authorization remain authoritative; Angular route/role guards improve navigation
only.

## Multi-tenancy

Tenant-owned tables include `tenant_id` where appropriate. Tenant context is resolved from the authenticated identity and
membership, never from a browser-supplied tenant selector. Tenant repositories scope reads and mutations and resource
authorization checks ownership/project/task relationships. Composite database constraints reduce cross-tenant relationship
errors. Super Admin platform APIs are separate from tenant business APIs.

## Database setup

Local PostgreSQL:

```powershell
# Example PostgreSQL 16 setup; create the role/database using pgAdmin or psql.
CREATE DATABASE projectsphere;
```

Copy [.env.example](.env.example) to an untracked root `.env` and configure `DB_*` values. The repository ignores `.env`.

For a disposable PostgreSQL integration-test database, set `PROJECTSPHERE_TEST_DATABASE_URL` in the test process:

```text
postgres://postgres:password@127.0.0.1:5432/projectsphere_test2?sslmode=disable
```

Do not use the normal application database for destructive test suites.

## Backend setup

From `backend/`:

```powershell
go mod download
go run ./cmd/migrate
go run ./cmd/api
```

The API listens on `HTTP_ADDR` (default `:8080`). Health:

```text
GET http://localhost:8080/health
```

## Frontend setup

From `frontend/`:

```powershell
npm ci
npm start
```

The development server uses `http://localhost:4200` and the development API base `http://localhost:8080`.

Production builds use relative API URLs and are served through Compose Nginx:

```text
Frontend: http://localhost
API: http://localhost/api/v1/...
Health: http://localhost/health
OpenAPI: http://localhost/openapi.yaml
```

## Environment configuration

Application variables include:

| Variable | Purpose |
|---|---|
| `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER`, `DB_PASSWORD`, `DB_SSLMODE` | PostgreSQL |
| `JWT_SECRET`, `JWT_ISSUER`, `JWT_TTL` | Authentication |
| `HTTP_ADDR` | API listen address |
| `ATTACHMENT_STORAGE_DIR`, `ATTACHMENT_MAX_BYTES`, `ATTACHMENT_ALLOWED_CONTENT_TYPES` | Attachment storage/validation |
| `CORS_ALLOWED_ORIGINS` | Allowed browser origins |
| `PROJECTSPHERE_TEST_DATABASE_URL` | PostgreSQL integration-test DSN |
| `SUPER_ADMIN_NAME`, `SUPER_ADMIN_EMAIL`, `SUPER_ADMIN_PASSWORD` | Initial platform Super Admin bootstrap |
| `NEW_SUPER_ADMIN_NAME`, `NEW_SUPER_ADMIN_EMAIL`, `NEW_SUPER_ADMIN_PASSWORD` | Additional CLI-created platform Super Admin |

Compose variables are documented in [compose.env.example](compose.env.example).

On API startup, ProjectSphere creates an initial Super Admin if no platform Super Admin exists. Local/Compose defaults
are:

- Email: `superadmin@projectsphere.local`
- Password: `ChangeMe123!`

Change these values outside local assessment and keep `SUPER_ADMIN_PASSWORD` out of source control and logs. This
application password is separate from PostgreSQL role/database passwords.

To provision another platform Super Admin with the host-run CLI:

```powershell
cd backend
$env:NEW_SUPER_ADMIN_NAME = "Second Platform Admin"
$env:NEW_SUPER_ADMIN_EMAIL = "superadmin2@example.com"
$env:NEW_SUPER_ADMIN_PASSWORD = "<strong application password>"
go run ./cmd/create-superadmin
Remove-Item Env:NEW_SUPER_ADMIN_NAME, Env:NEW_SUPER_ADMIN_EMAIL, Env:NEW_SUPER_ADMIN_PASSWORD
```

Database `DB_*` variables must already point to the migrated ProjectSphere database. The command creates the user and
will reject duplicate emails. For Docker, run the executable in the backend image with the database and new-user variables:

```powershell
docker compose run --rm -e NEW_SUPER_ADMIN_NAME="Second Platform Admin" `
  -e NEW_SUPER_ADMIN_EMAIL="superadmin2@example.com" `
  -e NEW_SUPER_ADMIN_PASSWORD="<strong application password>" `
  backend /app/create-superadmin
```

Only control-plane operators should be able to run this command. It is separate from public registration and tenant
user management, which cannot create platform Super Admin users.

## Migrations

Ent creates the base schema once. Numbered SQL migrations add or verify constraints and later schema changes. Run:

```powershell
cd backend
go run ./cmd/migrate
```

The migration command applies pending ledger entries and verifies the schema. A migration is not complete solely because
Ent can create tables; inspect the migration command and logs for constraint verification failures.

## Docker setup

From the repository root:

```powershell
docker compose up --build
```

Services:

- `postgres`: PostgreSQL with a persistent named volume
- `migrate`: one-shot migration
- `backend`: Go API
- `frontend`: Angular production build served by Nginx

Stop while retaining volumes:

```powershell
docker compose down
```

Clean database/attachment reset:

```powershell
docker compose down -v
```

See [Docker and Compose documentation](docs/DOCKER.md).

## Testing

Frontend:

```powershell
cd frontend
npm test -- --watch=false
npm run lint
npm run build
npm run format:check
```

Backend:

```powershell
cd backend
gofmt -l .
go vet ./...
go test -count=1 ./...
```

PostgreSQL integration suites:

```powershell
$env:PROJECTSPHERE_TEST_DATABASE_URL = "postgres://postgres:password@127.0.0.1:5432/projectsphere_test2?sslmode=disable"
cd backend
go test -count=1 -v ./internal/integration
go test -count=1 -v ./internal/auth/authorization ./internal/projects/repository
```

Playwright:

```powershell
cd frontend
npx playwright install chromium
npm run test:e2e
```

Live E2E requires migrated PostgreSQL and running frontend/API services. See [Test cases and results](docs/TEST_RESULTS.md).

## Lighthouse performance audits

Prerequisites: Node.js 22.19 or newer and npm 11.6.0. From `frontend/`, install dependencies (Puppeteer downloads
Chrome) and run the audit:

```powershell
npm ci --include=optional
npm run audit:lighthouse
```

The command builds the production Angular app and serves that build locally; it does not use `ng serve`. Three Lighthouse
passes are run for each route and device: the public home page (`/`) and login page (`/login`), on mobile and desktop.
No sign-in is required. Protected pages (`/dashboard`, `/projects`, and `/tasks`) are excluded because the current E2E
setup creates accounts dynamically through a live API and requires a migrated database; it does not provide a dedicated
Lighthouse test account or isolated backend fixture.

Full HTML and JSON reports for each pass, plus the median summary, are saved under `frontend/lighthouse-reports/`, which
is ignored by Git. In GitHub Actions, find the **Latest Lighthouse run** table in the Lighthouse job summary and download
the full reports from its `lighthouse-reports` artifact. README results are not rewritten by audit runs.

Scores and LCP, CLS, and TBT are Lighthouse lab measurements and vary by runner and emulated device; they are not
production-user telemetry. TBT is not real-user INP. The first CI run is a baseline; no arbitrary score thresholds are
used to fail the audit.

## API documentation

- Embedded OpenAPI: [backend/internal/openapi/openapi.yaml](backend/internal/openapi/openapi.yaml)
- Served at `GET /openapi.yaml`
- Project/task API notes: [projects-api.md](backend/docs/projects-api.md) and [tasks-api.md](backend/docs/tasks-api.md)
- Fixed roles and user provisioning: [roles-and-permissions.md](backend/docs/roles-and-permissions.md)
- Endpoint summary: [API documentation](docs/API.md)

## CI/CD

GitHub Actions workflow: [.github/workflows/ci.yml](.github/workflows/ci.yml)

The CI workflow checks formatting, backend vet/tests against a migrated PostgreSQL service, frontend lint/unit tests/build,
an end-to-end browser workflow, and Docker image builds. Check the latest workflow run for its result.

## Assessment documentation

- [System architecture](docs/ARCHITECTURE.md)
- [ER diagram](docs/ER_DIAGRAM.md)
- [API documentation](docs/API.md)
- [Test cases and results](docs/TEST_RESULTS.md)
- [Assessment checklist](docs/ASSESSMENT_CHECKLIST.md)
- [Demo sequence](docs/DEMO.md)
- [Docker setup](docs/DOCKER.md)
