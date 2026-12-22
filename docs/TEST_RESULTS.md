# Test cases and execution results

## Latest local checks

| Area | Command/check | Result |
|---|---|---|
| Backend | `go test -count=1 ./...` from `backend/` | Passed |
| Backend static analysis | `go vet ./...` from `backend/` | Passed |
| PostgreSQL integration | `go test -count=1 -v ./internal/integration` | Skipped: `PROJECTSPHERE_TEST_DATABASE_URL` is not configured |
| Frontend unit tests | `npm test -- --watch=false` from `frontend/` | Passed: 17 files, 41 tests |
| Frontend lint | `npm run lint` | Passed |
| Frontend formatting | `npm run format:check` | Passed |
| Frontend build | `npm run build` | Passed; existing Users-page SCSS budget warning remains (383 bytes over 4 KB) |
| Patch whitespace | `git diff --check` | Passed |
| Playwright discovery | `npx playwright test --list` | Passed: 2 E2E tests discovered |
| Playwright E2E | Not run locally | Requires PostgreSQL and a running backend; CI is configured to run it |
| Docker Compose | Not rerun with these changes | Verify in the target environment |
| GitHub Actions | Not run with these changes | Check the latest workflow run |

PostgreSQL-backed integration tests require a **disposable, migrated** database and the
`PROJECTSPHERE_TEST_DATABASE_URL` environment variable. The CI workflow now starts PostgreSQL, applies migrations, and
runs backend integration tests. A separate CI job starts the API and runs the Playwright workflow against the database.
Those workflow jobs still need a successful GitHub Actions run to confirm in that environment.

## Important regression cases

| ID | Area | Case | Expected |
|---|---|---|---|
| SEC-1 | Authentication | Missing, invalid, expired, or revoked JWT | `401` |
| SEC-2 | RBAC | Super Admin or Team Member attempts tenant project/task management | Denied |
| SEC-3 | Tenant isolation | Organization A reads or mutates Organization B project/task | Safely inaccessible |
| SEC-4 | Tenant context | Request supplies a tenant override | It cannot select authorization scope |
| ORG-1 | Organization users | Duplicate email or assigning Super Admin as a tenant role | Conflict or rejected |
| PROJ-1 | Projects | Create, update, list/filter/sort priority, archive | Authorized tenant operation succeeds |
| PROJ-2 | Membership | Add duplicate or cross-tenant user | Conflict or not found |
| TASK-1 | Tasks | Create, assign, filter, and transition status | Authorized workflow succeeds |
| TASK-2 | Task status | Team Member uses a disallowed transition | Rejected |
| DASH-1 | Dashboard | Admin changes a task to in-progress; task is overdue | Counts reflect database records |
| COM-1 | Comments | User comments on a task outside permitted scope | Rejected |
| ATT-1 | Attachments | Upload/download with invalid type, size, or resource scope | Rejected |
| AUD-1 | Audit | Project/task/comment mutations | Tenant audit log records actor/action/entity |
| ADM-1 | Platform | Tenant role calls platform organization API | Forbidden |

The database workflow and audit assertions are present in PostgreSQL integration tests; they were not executed locally
because no disposable database URL was available.

## Remaining verification

- Run the new PostgreSQL and Playwright jobs in GitHub Actions.
- Re-run Docker Compose checks against the final code.
- Record final screenshots/demo after a verified live run.
- Obtain an independent security review before production deployment.
