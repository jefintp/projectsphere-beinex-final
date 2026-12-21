# Task API

All routes require `Authorization: Bearer <JWT>`. Tenant context and creator identity are derived from the verified
identity; request bodies do not accept `tenant_id` or `created_by`.

## Access and status rules

- Organization Admins and Project Managers can manage tasks within their organization.
- Team Members can view tasks assigned to them in projects where they have active project membership.
- Team Members may update status only: `TODO` → `IN_PROGRESS`, `IN_PROGRESS` → `REVIEW`, `REVIEW` → `IN_PROGRESS`.
  Existing `BLOCKED` tasks can also be moved to `IN_PROGRESS`. Team Members cannot mark tasks `COMPLETED`.
- Assignees must have an active organization membership and active membership in the task's project.
- Super Admins have no implicit access to tenant tasks.
- Every task lookup and mutation is tenant-scoped. Cross-tenant or otherwise inaccessible task IDs return `404`.

## Endpoints

| Method | Path | Purpose |
|---|---|---|
| `POST` | `/api/v1/tasks` | Create a task |
| `GET` | `/api/v1/tasks` | Search and list visible tasks |
| `GET` | `/api/v1/tasks/{taskID}` | Get task details |
| `PUT` | `/api/v1/tasks/{taskID}` | Replace editable task details |
| `DELETE` | `/api/v1/tasks/{taskID}` | Delete a task |
| `GET` | `/api/v1/tasks/{taskID}/comments` | List task comments |
| `POST` | `/api/v1/tasks/{taskID}/comments` | Add a task comment |
| `PATCH` | `/api/v1/tasks/{taskID}/assignee` | Assign a project member |
| `PATCH` | `/api/v1/tasks/{taskID}/status` | Update task status |

Create request:

```json
{
  "project_id": "d4a0b7f9-3a4b-4c0c-957f-1cc32e0c9091",
  "title": "Review onboarding flow",
  "description": "Check the new organization setup steps",
  "priority": "HIGH",
  "due_date": "2026-06-30",
  "assigned_user_id": "d1f6b52d-28ed-4ca4-bcd6-f4bf8efc6c11"
}
```

Successful create response (`201 Created`):

```json
{
  "task": {
    "id": "ef364785-66b9-4bf1-9dad-0e1633732e63",
    "tenant_id": "b9c84e7d-20af-4e8d-a5ef-21e0e6f4ce1a",
    "project_id": "d4a0b7f9-3a4b-4c0c-957f-1cc32e0c9091",
    "title": "Review onboarding flow",
    "description": "Check the new organization setup steps",
    "status": "TODO",
    "priority": "HIGH",
    "due_date": "2026-06-30",
    "assigned_user_id": "d1f6b52d-28ed-4ca4-bcd6-f4bf8efc6c11",
    "assigned_user": {
      "id": "d1f6b52d-28ed-4ca4-bcd6-f4bf8efc6c11",
      "name": "Alex Morgan",
      "email": "alex@example.com"
    },
    "created_by": {
      "id": "68c1bec5-8fc7-4624-b86b-94f28fc463fb",
      "name": "Jamie Lee",
      "email": "jamie@example.com"
    },
    "created_at": "2026-05-01T10:00:00Z",
    "updated_at": "2026-05-01T10:00:00Z"
  }
}
```

`priority` defaults to `MEDIUM`; supported priorities are `LOW`, `MEDIUM`, `HIGH`, and `URGENT`. Status defaults to
`TODO`; writable statuses are `TODO`, `IN_PROGRESS`, `REVIEW`, and `COMPLETED`. The legacy `BLOCKED` status remains
available for filtering existing tasks but cannot be newly assigned through the API. Dates use `YYYY-MM-DD`.

List query parameters:

- `q`: case-insensitive search over title and description.
- `project_id`, `status`, `priority`, `assigned_user_id`: optional filters.
- `due_after` and `due_before`: inclusive `YYYY-MM-DD` due-date range filters; `due_after` must not follow `due_before`.
- `sort_by`: `title`, `created_at`, `updated_at`, `due_date`, `status`, or `priority` (default `updated_at`).
- `sort_order`: `asc` or `desc` (default `desc`).
- `page` and `page_size`: default to `1` and `20`; maximum page size is `100`.

Example:

```http
GET /api/v1/tasks?status=IN_PROGRESS&priority=HIGH&page=1&page_size=20
Authorization: Bearer <JWT>
```

List response (`200 OK`):

```json
{
  "tasks": [],
  "page": 1,
  "page_size": 20,
  "total": 0
}
```

Task comments are available only to users who can access the parent task. Comment authors and tenant IDs are derived
from the authenticated identity; the request accepts only `content`. Content must contain non-whitespace text and be
at most 5,000 characters. Comments are returned oldest first.

Create a comment:

```http
POST /api/v1/tasks/{taskID}/comments
Authorization: Bearer <JWT>
Content-Type: application/json

{"content": "The review is complete."}
```

Successful creation returns `201 Created` with a `comment` object containing its author and `created_at` timestamp.
Team Members can only comment on tasks they are assigned to and can access through active project membership.

Status request:

```json
{"status": "REVIEW"}
```

Assignee request:

```json
{"assigned_user_id": "d1f6b52d-28ed-4ca4-bcd6-f4bf8efc6c11"}
```

Successful creation returns `201`; reads and updates return `200`; deletion returns `204`. Invalid input returns `400`,
unauthenticated requests `401`, disallowed actions `403`, unavailable or cross-tenant resources `404`, and conflicting
status updates or deletion of a task with dependent records return `409`.

## Database migration

Migration `004_task_creator_and_statuses.sql` adds the creator membership relationship and index, then maps existing
`DONE` statuses to `COMPLETED`. Migration `005_comment_content_validation.sql` constrains comment content to 1 to 5,000
non-whitespace characters. Apply pending migrations from `backend` with:

```powershell
go run ./cmd/migrate
```
