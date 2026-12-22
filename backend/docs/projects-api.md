# Project API

All routes require `Authorization: Bearer <JWT>`. Tenant context is derived from the verified identity; request bodies do not accept `tenant_id`.

## Project access

- Organization Admins and Project Managers can create and manage projects in their active organization.
- Project Managers use the existing project authorization policy; all project reads and writes remain tenant-scoped.
- Team Members can list and view projects with their active project membership.
- Super Admins have no implicit access to tenant projects.
- Project membership changes are restricted to Organization Admins and Project Managers. Added users must have an active membership in the same organization.

## Endpoints

| Method | Path | Purpose |
|---|---|---|
| `POST` | `/api/v1/projects` | Create a project |
| `GET` | `/api/v1/projects` | Search and list visible projects |
| `GET` | `/api/v1/projects/{projectID}` | Get project details |
| `PUT` | `/api/v1/projects/{projectID}` | Replace editable project details |
| `DELETE` | `/api/v1/projects/{projectID}` | Archive the project (does not physically delete it) |
| `POST` | `/api/v1/projects/{projectID}/members` | Add or reactivate a project member |
| `GET` | `/api/v1/projects/{projectID}/members` | List active project members |
| `GET` | `/api/v1/projects/{projectID}/eligible-members` | List active tenant users not already in the project |
| `DELETE` | `/api/v1/projects/{projectID}/members/{userID}` | Remove a project member |

Create request:

```json
{
  "name": "Website refresh",
  "description": "Rework the public site",
  "status": "PLANNED",
  "priority": "MEDIUM",
  "start_date": "2026-03-01",
  "end_date": "2026-06-30"
}
```

`status` defaults to `PLANNED`; supported values are `PLANNED`, `ACTIVE`, `ON_HOLD`, `COMPLETED`, and `ARCHIVED`. Dates use `YYYY-MM-DD`; the end date cannot precede the start date. The server records `tenant_id` and `created_by` from the authenticated identity.

`priority` defaults to `MEDIUM`; supported values are `LOW`, `MEDIUM`, `HIGH`, and `URGENT`. Updates require a priority.

List query parameters:

- `q`: case-insensitive search over project name and description.
- `status`: optional status filter.
- `priority`: optional priority filter.
- `sort_by`: `name`, `created_at`, `updated_at`, `start_date`, or `priority` (default `updated_at`).
- `sort_order`: `asc` or `desc` (default `desc`).
- `page` and `page_size`: default to `1` and `20`; maximum page size is `100`.

Add-member request:

```json
{"user_id": "d4a0b7f9-3a4b-4c0c-957f-1cc32e0c9091"}
```

Eligible-member listing is available only to Organization Admins and Project Managers. It supports `q`, `page`, and
`page_size`; results are derived from active memberships in the authenticated tenant and exclude active project members.
Project responses include active Project Manager members in `project_managers`. When no manager is assigned and the
project creator is a Project Manager, the creator is used as the displayed manager.

Eligible-member response:

```json
{
  "users": [
    {
      "user": {
        "id": "d4a0b7f9-3a4b-4c0c-957f-1cc32e0c9091",
        "name": "Alex Chen",
        "email": "alex@example.com"
      },
      "role_code": "TEAM_MEMBER"
    }
  ],
  "page": 1,
  "page_size": 20,
  "total": 1
}
```

Successful creation returns `201`; reads and updates return `200`; archive/removal return `204`. Invalid input returns `400`, unauthenticated requests `401`, disallowed actions `403`, unavailable or cross-tenant resources `404`, and duplicate membership `409`.

## Database migration

Project creator membership is added by `003_project_creator.sql`; project priority is added by
`008_project_priority.sql`. Apply pending migrations from `backend` with:

```powershell
go run ./cmd/migrate
```
