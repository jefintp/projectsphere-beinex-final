# ProjectSphere Backend

ProjectSphere's backend is a REST API built with Go, Gin, Ent, and PostgreSQL. It provides registration and
authentication, tenant organization/user management, project and project membership management, task management, and
database-backed notifications.

## Architecture

The API uses a layered design:

1. Gin routes compose authentication, tenant-role, and resource-access middleware.
2. Handlers decode requests, call services, and write JSON/HTTP responses.
3. Services validate business rules, authorize actions, and coordinate repository calls.
4. Repositories use Ent for PostgreSQL access and scope tenant-owned reads and mutations.
5. Ent schemas in `ent/schema` define the data model; generated Ent code is in `ent`.
6. SQL migrations add integrity constraints that need to span tenant-owned relationships.

The API server verifies the database schema at startup. Run migrations separately before starting the API.

## Backend structure

```text
backend/
  cmd/
    api/                 API server entry point and dependency wiring
    create-superadmin/   One-shot CLI for provisioning additional platform Super Admins
    migrate/             Database migration command
  docs/
    projects-api.md      Project behavior, filters, and examples
    roles-and-permissions.md Built-in roles and tenant user provisioning
    tasks-api.md         Task behavior, filters, and examples
  ent/
    schema/              Source-of-truth Ent schemas
    ...                  Generated Ent client, queries, and migration schema
  internal/
    auth/                Registration, login, JWT sessions, middleware, RBAC
  attachments/         Tenant-scoped task attachment API and local storage
    config/              Environment-based database and JWT configuration
    database/            PostgreSQL connection, Ent client, migrations, verification
    health/              Database-aware health endpoint
    integration/         Opt-in PostgreSQL API workflow tests
    openapi/              Embedded OpenAPI specification and route
    organization/        Organization profile and user management
    projects/            Projects and project memberships
    tasks/               Tasks, assignments, search, and status changes
    notifications/       Recipient-scoped notification API and transactional event creation
  migrations/            Versioned PostgreSQL integrity migrations
```

## Environment variables

The API and migration commands load `.env` from the current directory or its parent. From `backend/`, that allows a
root `.env` to be loaded. Start with the repository's root `.env.example`; do not commit a real `.env`.

| Variable | Required | Default | Description |
|---|---:|---|---|
| `DB_HOST` | Yes | `localhost` | PostgreSQL server host |
| `DB_PORT` | Yes | `5432` | PostgreSQL port, 1–65535 |
| `DB_NAME` | Yes | — | Database name |
| `DB_USER` | Yes | — | Database login |
| `DB_PASSWORD` | Yes | — | Database password |
| `DB_SSLMODE` | No | `disable` | PostgreSQL SSL mode; use an appropriate verified mode outside local development |
| `DB_MAX_OPEN_CONNS` | No | `25` | Maximum open database connections; positive integer |
| `DB_MAX_IDLE_CONNS` | No | `5` | Idle connections; from 0 through `DB_MAX_OPEN_CONNS` |
| `DB_CONN_MAX_LIFETIME` | No | `30m` | Connection lifetime, Go duration syntax |
| `DB_CONNECT_TIMEOUT` | No | `5s` | Database connection and ping timeout |
| `DB_MIGRATION_TIMEOUT` | No | `2m` | Migration command timeout |
| `JWT_SECRET` | Yes | — | HMAC signing secret; at least 32 bytes, keep private |
| `JWT_ISSUER` | No | `projectsphere` | JWT issuer claim |
| `JWT_TTL` | No | `15m` | Token lifetime; positive and no longer than 24 hours |
| `HTTP_ADDR` | No | `:8080` | HTTP listen address |
| `ATTACHMENT_STORAGE_DIR` | No | `var/attachments` | Private local storage directory, relative to the process working directory |
| `ATTACHMENT_MAX_BYTES` | No | `10485760` | Maximum uploaded file size in bytes; positive integer |
| `ATTACHMENT_ALLOWED_CONTENT_TYPES` | No | `application/pdf,image/jpeg,image/png,text/plain,application/msword,application/vnd.openxmlformats-officedocument.wordprocessingml.document` | Comma-separated exact media types, detected from file content |

Use distinct, random secrets outside local development. Do not send secrets, password hashes, or JWTs to logs or source
control.

## PostgreSQL setup

Install/start PostgreSQL and create a local role and database using an administrator account. Replace the placeholder
with a local-only password:

```sql
CREATE ROLE projectsphere LOGIN PASSWORD 'replace-with-a-local-secret';
CREATE DATABASE projectsphere OWNER projectsphere;
```

Copy the example environment file and set its database values:

```powershell
Copy-Item .env.example .env
```

The example uses `DB_SSLMODE=disable` for local development. Configure PostgreSQL TLS and a suitable SSL mode for
remote or production database connections.

## Ent schema and migrations

Ent schema source files are under `ent/schema`. If a schema changes, regenerate Ent code from `backend/`:

```powershell
go generate ./ent
```

Apply and verify the database schema:

```powershell
go run ./cmd/migrate
```

The migration command creates the Ent schema once, applies pending numbered SQL migrations in order, and verifies the
expected tables, indexes, foreign keys, and named integrity constraints. Current SQL migrations are:

- `001_tenant_integrity.sql`
- `002_auth_sessions.sql`
- `003_project_creator.sql`
- `004_task_creator_and_statuses.sql`
- `005_comment_content_validation.sql`
- `006_notification_event_resources.sql`
- `007_tenant_contact.sql`
- `008_project_priority.sql`

The API does not automatically migrate the database. It fails startup if schema verification fails.
Task attachment metadata and tenant/task/uploader foreign-key constraints are already part of the Ent schema and
`001_tenant_integrity.sql`; enabling the attachment API requires no additional migration.
The notification migration adds event types and optional task/project references with composite tenant foreign keys.

## Start the application

From the repository root, after PostgreSQL and environment variables are configured:

```powershell
Set-Location backend
go run ./cmd/migrate
go run ./cmd/api
```

The API listens on `HTTP_ADDR` (default `:8080`). Confirm availability and PostgreSQL connectivity with:

```http
GET http://localhost:8080/health
```

A healthy response is `200` with `{"status":"ok","database":"ok"}`. If PostgreSQL cannot be reached, the endpoint
returns `503` with a generic unavailable status and does not expose database error details.

## Authentication flow

On API startup, ProjectSphere creates an initial platform Super Admin only if no platform Super Admin exists. Local defaults
are `superadmin@projectsphere.local` / `ChangeMe123!`; override `SUPER_ADMIN_NAME`, `SUPER_ADMIN_EMAIL`, and
`SUPER_ADMIN_PASSWORD` for non-local use. The bootstrap password is an application login password, not a PostgreSQL role
password. It is hashed before persistence and should be changed outside local assessment.

To create an additional platform Super Admin, run the one-shot command from `backend/` after setting its three
environment variables. The database must already be migrated:

```powershell
$env:NEW_SUPER_ADMIN_NAME = "Second Platform Admin"
$env:NEW_SUPER_ADMIN_EMAIL = "superadmin2@example.com"
$env:NEW_SUPER_ADMIN_PASSWORD = "<strong application password>"
go run ./cmd/create-superadmin
Remove-Item Env:NEW_SUPER_ADMIN_NAME, Env:NEW_SUPER_ADMIN_EMAIL, Env:NEW_SUPER_ADMIN_PASSWORD
```

In Docker Compose, use `docker compose run --rm` with the backend image and pass those variables with `-e`, followed by
`/app/create-superadmin`. The command validates the input, bcrypt-hashes the password, creates an active
`SUPER_ADMIN` without tenant membership, and fails if the email already belongs to a user. It never logs the password.
Limit command execution and access to its environment variables to trusted platform operators; this is not a public API
or tenant-user-management feature.

1. `POST /api/v1/auth/register` creates a tenant, the initial Organization Admin, and tenant roles in one transaction.
   Passwords are bcrypt-hashed. Registration does not accept a role or tenant ID.
2. `POST /api/v1/auth/login` verifies email/password and active account/membership state. The API issues a signed,
   expiring JWT and persists its session.
3. Send `Authorization: Bearer <JWT>` to protected endpoints. The API validates the signature and expiry, resolves the
   server-side session, and verifies the current user, role, membership, and tenant state.
4. `GET /api/v1/auth/me` returns the authenticated profile.
5. `POST /api/v1/auth/logout` revokes the current session; subsequent requests with that token are rejected.

Example registration request:

```http
POST /api/v1/auth/register
Content-Type: application/json

{
  "organization_name": "Northwind Studio",
  "admin_name": "Jordan Lee",
  "email": "jordan@example.com",
  "password": "replace-with-a-long-password"
}
```

Example login response:

```json
{
  "access_token": "<signed-jwt>",
  "token_type": "Bearer",
  "expires_in": 900,
  "user": {
    "id": "8b0d2735-6829-4be3-a39b-e8d0294c589f",
    "name": "Jordan Lee",
    "email": "jordan@example.com",
    "role": "ORGANIZATION_ADMIN",
    "tenant_id": "255e9401-b414-4ed1-b994-8620a864154e",
    "organization_name": "Northwind Studio"
  }
}
```

## RBAC

| Role | Implemented access |
|---|---|
| `SUPER_ADMIN` | Platform-level identity only. No implicit access to tenant organization, project, or task APIs. |
| `ORGANIZATION_ADMIN` | Manage organization profile and users; manage all projects and tasks in the active tenant. |
| `PROJECT_MANAGER` | Manage projects, project members, and tasks in the active tenant. |
| `TEAM_MEMBER` | View projects with active membership; view assigned tasks in active project memberships; update task status only through permitted transitions. |

Role checks and resource ownership checks are enforced by the backend. Route guards or client-side role state do not grant
access. Tenant user management cannot assign `SUPER_ADMIN`, and users cannot change their own role through the regular
profile update route.

## Multi-tenant model

The backend uses one PostgreSQL database and shared tables. Tenant-owned rows carry `tenant_id`; tenant memberships
connect users to a tenant-scoped role. The tenant context comes from the authenticated server-side identity and is never
selected by a request body or query parameter.

Repositories scope tenant-owned queries and mutations by tenant. Resource authorization also checks project membership
and task assignment where applicable. Composite database constraints prevent invalid cross-tenant relationships such as
an assignment to a membership outside the task's project. Notification queries additionally scope by the recipient
membership and authenticated user; read actions cannot modify another user's notifications. Super Admin has no
implicit tenant business-data bypass and cannot access tenant notifications.

## Implemented API endpoints

All endpoints are under `http://localhost:8080`. Protected endpoints require a Bearer JWT. Cross-tenant and inaccessible
resource IDs are returned as not found to avoid disclosing resource existence.

### Authentication

| Method | Path | Access / behavior |
|---|---|---|
| `POST` | `/api/v1/auth/register` | Public; register tenant and initial Organization Admin |
| `POST` | `/api/v1/auth/login` | Public; authenticate and issue JWT |
| `GET` | `/api/v1/auth/me` | Any authenticated role; current profile |
| `POST` | `/api/v1/auth/logout` | Any authenticated role; revoke current session |

### Dashboard

`GET /api/v1/dashboard` returns a role-specific response using the authenticated identity. Tenant metrics are scoped by the
server-resolved organization membership; a browser-supplied `tenant_id` does not select or expand dashboard scope.
Super Admin receives only platform organization totals, while tenant business metrics are limited to that user's
organization and project/task permissions.

```http
GET /api/v1/dashboard
Authorization: Bearer <JWT>
```

An Organization Admin response includes tenant totals and recent audit activity. A Project Manager response includes
project progress and team task counts. A Team Member response includes only assigned tasks in active project memberships
and upcoming deadlines within the next seven days. Pending means `TODO`; overdue means due before the current UTC date and
not `COMPLETED`. Project progress is returned for the eight most recently updated projects. Upcoming deadline counts
cover the next seven days, while the response lists at most five deadlines.

Recent activity reads the five newest tenant-scoped audit records. The current mutation APIs do not yet write `AuditLog`
records, so this list remains empty until audit-event recording is added. Empty audit history and deadline lists are
returned as empty arrays.

### Organization

All organization routes require `ORGANIZATION_ADMIN`; organization scope comes from the identity.

| Method | Path | Behavior |
|---|---|---|
| `GET` | `/api/v1/organization` | Get organization profile |
| `PATCH` | `/api/v1/organization` | Update organization name |
| `GET` | `/api/v1/organization/users` | Paginated organization users |
| `POST` | `/api/v1/organization/users` | Create organization user |
| `PATCH` | `/api/v1/organization/users/{userID}` | Update name/email |
| `PATCH` | `/api/v1/organization/users/{userID}/role` | Change tenant role |
| `POST` | `/api/v1/organization/users/{userID}/deactivate` | Deactivate membership |

Example user creation:

```http
POST /api/v1/organization/users
Authorization: Bearer <JWT>
Content-Type: application/json

{
  "name": "Casey Morgan",
  "email": "casey@example.com",
  "password": "replace-with-a-long-password",
  "role_code": "TEAM_MEMBER"
}
```

### Projects

Organization Admins and Project Managers manage tenant projects. Team Members can list/view projects where they have
active project membership.

| Method | Path | Behavior |
|---|---|---|
| `POST` | `/api/v1/projects` | Create project |
| `GET` | `/api/v1/projects` | Search/filter/sort/page visible projects |
| `GET` | `/api/v1/projects/{projectID}` | Get project |
| `PUT` | `/api/v1/projects/{projectID}` | Replace editable project details |
| `DELETE` | `/api/v1/projects/{projectID}` | Archive project; does not physically delete |
| `POST` | `/api/v1/projects/{projectID}/members` | Add or reactivate same-tenant member |
| `GET` | `/api/v1/projects/{projectID}/members` | List active members |
| `DELETE` | `/api/v1/projects/{projectID}/members/{userID}` | Remove member |

Project list supports `q`, `status`, `sort_by`, `sort_order`, `page`, and `page_size`.
See [projects-api.md](docs/projects-api.md) for request details and filters.

Example create request:

```http
POST /api/v1/projects
Authorization: Bearer <JWT>
Content-Type: application/json

{"name":"Website refresh","description":"Rework the public site","status":"PLANNED"}
```

### Tasks

Organization Admins and Project Managers manage tenant tasks. Team Members see assigned tasks in active project
memberships and may update status only through permitted transitions.

| Method | Path | Behavior |
|---|---|---|
| `POST` | `/api/v1/tasks` | Create task |
| `GET` | `/api/v1/tasks` | Search/filter/sort/page visible tasks |
| `GET` | `/api/v1/tasks/{taskID}` | Get task |
| `PUT` | `/api/v1/tasks/{taskID}` | Replace editable task details |
| `DELETE` | `/api/v1/tasks/{taskID}` | Delete task if it has no dependent comments/attachments |
| `PATCH` | `/api/v1/tasks/{taskID}/assignee` | Assign active project member |
| `PATCH` | `/api/v1/tasks/{taskID}/status` | Update status |
| `GET` | `/api/v1/tasks/{taskID}/attachments` | List task attachments |
| `POST` | `/api/v1/tasks/{taskID}/attachments` | Upload one multipart file |
| `GET` | `/api/v1/tasks/{taskID}/attachments/{attachmentID}` | Download an authorized attachment |

Task list supports `q`, `project_id`, `status`, `priority`, `assigned_user_id`, `sort_by`, `sort_order`, `page`, and
`page_size`. Writable statuses are `TODO`, `IN_PROGRESS`, `REVIEW`, and `COMPLETED`; existing `BLOCKED` is a
legacy filter value. Team Member transitions are restricted; see [tasks-api.md](docs/tasks-api.md).

Example request and response shape:

```http
POST /api/v1/tasks
Authorization: Bearer <JWT>
Content-Type: application/json

{"project_id":"d4a0b7f9-3a4b-4c0c-957f-1cc32e0c9091","title":"Review onboarding flow","priority":"HIGH"}
```

```json
{
  "task": {
    "id": "ef364785-66b9-4bf1-9dad-0e1633732e63",
    "tenant_id": "b9c84e7d-20af-4e8d-a5ef-21e0e6f4ce1a",
    "project_id": "d4a0b7f9-3a4b-4c0c-957f-1cc32e0c9091",
    "title": "Review onboarding flow",
    "description": "",
    "status": "TODO",
    "priority": "HIGH",
    "created_at": "2026-12-21T07:30:00Z",
    "updated_at": "2026-12-21T07:30:00Z"
  }
}
```

### Task attachments

All attachment operations require authenticated access to the parent task. The backend derives the tenant and uploader
from the authenticated identity. Uploads are size-limited, content-sniffed against the configured exact media-type
allowlist, and stored under opaque server-generated keys. Original filenames are display metadata only; physical paths
are never returned. Downloads use `Content-Disposition: attachment`, `X-Content-Type-Options: nosniff`, and private
no-store caching.

```powershell
curl.exe -X POST "http://localhost:8080/api/v1/tasks/<task-id>/attachments" `
  -H "Authorization: Bearer <JWT>" `
  -F "file=@C:\path\to\report.pdf"
```

The upload response contains attachment metadata (`id`, `task_id`, `original_filename`, `content_type`, `size_bytes`,
`uploaded_by`, and `created_at`), but not the local storage key. `413` indicates the configured size limit was exceeded;
`415` indicates the detected media type is not allowed. The local storage folder is ignored by Git.

### Notifications

Notification endpoints are available to Organization Admins, Project Managers, and Team Members. They are always scoped
to the authenticated user's active tenant membership; the API does not accept a tenant selector or recipient ID.

| Method | Path | Behavior |
|---|---|---|
| `GET` | `/api/v1/notifications` | List the authenticated user's notifications; returns `unread_count` for all pages |
| `PATCH` | `/api/v1/notifications/{notificationID}/read` | Mark one owned notification as read |
| `PATCH` | `/api/v1/notifications/read-all` | Mark all notifications owned by the user as read |

The list accepts `page` (default `1`) and `page_size` (default `20`, maximum `100`). Event notifications are created in
the same database transaction as their triggering change:

- Task assignment and reassignment notify the new assignee.
- Task status changes and new comments notify the task creator and current assignee, excluding the actor.
- Project membership additions notify the member who was added.

Notifications include an event type and an optional task or project ID for navigation. Deleting a task or project also
removes its linked notifications; tenant/user ownership constraints remain enforced by the database and repository.

Example list response:

```json
{
  "notifications": [
    {
      "id": "d4a0b7f9-3a4b-4c0c-957f-1cc32e0c9091",
      "event_type": "TASK_ASSIGNED",
      "message": "You were assigned task \"Review onboarding flow\".",
      "is_read": false,
      "task_id": "ef364785-66b9-4bf1-9dad-0e1633732e63",
      "created_at": "2026-12-21T07:30:00Z",
      "updated_at": "2026-12-21T07:30:00Z"
    }
  ],
  "unread_count": 1,
  "page": 1,
  "page_size": 20,
  "total": 1
}
```

```http
PATCH /api/v1/notifications/d4a0b7f9-3a4b-4c0c-957f-1cc32e0c9091/read
Authorization: Bearer <JWT>
```

## HTTP status and error format

Successful create operations return `201`; reads and updates return `200`; archive, remove, and delete operations return
`204`. Errors use `{"error":{"code":"...","message":"..."}}`.

- `400`: invalid or missing request data
- `401`: missing, invalid, expired, or revoked authentication
- `403`: role/action is not allowed
- `404`: resource is missing or inaccessible in the authenticated tenant
- `409`: duplicate or state conflict
- `413`: uploaded file exceeds the configured size limit
- `415`: detected upload media type is not allowed
- `500`: unexpected error; internal database details are not returned
- `503`: health check cannot reach PostgreSQL

## OpenAPI

The OpenAPI 3.0.3 specification lists only implemented routes and is embedded in the API binary:

- In the repository: [`internal/openapi/openapi.yaml`](internal/openapi/openapi.yaml)
- When the server is running: `GET /openapi.yaml`

Load that URL or file in Swagger UI or another OpenAPI-compatible viewer.

## Tests

From `backend/`:

```powershell
go test ./...
go vet ./...
```

To start a temporary PostgreSQL 16 container, apply migrations, and run the full backend suite (from `backend/`):

```powershell
.\scripts\test-with-postgres.ps1
```

The PostgreSQL API workflow and repository/tenant-isolation integration tests require a **disposable, migrated**
PostgreSQL database. Point the normal `DB_*` settings at that database and set `PROJECTSPHERE_TEST_DATABASE_URL` to
its PostgreSQL connection URL before running tests. Without it, those integration tests skip; unit and route tests still
run.
