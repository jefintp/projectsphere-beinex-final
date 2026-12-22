# API documentation

The machine-readable API specification is [backend/internal/openapi/openapi.yaml](../backend/internal/openapi/openapi.yaml).
Run the API and open `GET /openapi.yaml`. The current specification may not list every audit/platform route; route
registration and handler code are authoritative for newly added platform/audit endpoints.

## Core route groups

| Area | Examples |
|---|---|
| Authentication | `POST /api/v1/auth/register`, `POST /api/v1/auth/login`, `GET /api/v1/auth/me`, `POST /api/v1/auth/logout` |
| Dashboard | `GET /api/v1/dashboard` |
| Organization | `/api/v1/organization`, `/api/v1/organization/users...` |
| Projects | `/api/v1/projects...` |
| Tasks | `/api/v1/tasks...` |
| Comments | `GET/POST /api/v1/tasks/{taskID}/comments` |
| Attachments | `/api/v1/tasks/{taskID}/attachments...` |
| Notifications | `/api/v1/notifications...` |
| Tenant audit logs | `GET /api/v1/audit-logs` |
| Platform | `/api/v1/admin/organizations...`, `GET /api/v1/admin/audit-logs` |
| Health | `GET /health` |

Protected routes require `Authorization: Bearer <JWT>`. Tenant and role access is derived server-side.

## Error format

Errors use the application's JSON error envelope:

```json
{"error":{"code":"forbidden","message":"You are not allowed to perform this action."}}
```

Common statuses include `400`, `401`, `403`, `404`, `409`, `413`, `415`, `500`, and `503`.
