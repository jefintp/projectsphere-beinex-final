# Test cases and execution results

## Executed locally

| Area | Command/check | Result |
|---|---|---|
| Frontend unit tests | `npm test -- --watch=false` | Passed: 16 files, 38 tests |
| Frontend lint | `npm run lint` | Passed |
| Frontend build | `npm run build` | Passed |
| Frontend format | `npm run format:check` | Passed |
| Backend tests | `go test -count=1 ./...` | Passed |
| Backend vet | `go vet ./...` | Passed |
| PostgreSQL workflow | `go test -count=1 -v ./internal/integration` with disposable migrated DB | Passed |
| PostgreSQL authorization/isolation | authorization and project repository integration packages | Passed |
| Playwright | Live complete workflow and cross-tenant workflow | Passed in earlier verified run |
| Docker Compose | clean `down -v`, build/up, health/frontend/migration checks | Passed |
| GitHub Actions | run `50978182973` | Success |

Backend integration results depend on `PROJECTSPHERE_TEST_DATABASE_URL` and a migrated disposable database. With the
variable unset, integration tests skip rather than execute.

## Critical test cases

| ID | Area | Case | Expected |
|---|---|---|---|
| SEC-1 | Authentication | Missing/invalid/expired JWT | `401` |
| SEC-2 | RBAC | Tenant role attempts forbidden operation | `403` |
| SEC-3 | Tenant isolation | Organization A reads Organization B project/task | Safe `404`/not authorized |
| SEC-4 | Tenant isolation | Browser supplies tenant override | Request cannot select scope |
| ORG-1 | Organization users | Create duplicate email | Conflict |
| ORG-2 | Organization users | Assign Super Admin through tenant management | Rejected |
| PROJ-1 | Projects | Create/list/update/archive | Authorized tenant project operations succeed |
| PROJ-2 | Membership | Add duplicate/cross-tenant member | Conflict/not found |
| TASK-1 | Tasks | Create/assign/filter/status update | Authorized workflow succeeds |
| TASK-2 | Task status | Team Member uses permitted transition | Succeeds only within permitted transitions |
| COM-1 | Comments | Authorized/unauthorized task comment | Authorized succeeds; inaccessible task is rejected |
| ATT-1 | Attachments | Upload/download | Tenant/task authorized only; size/type validated |
| NOT-1 | Notifications | List/mark/read-all | Only recipient's tenant notifications are accessible |
| AUD-1 | Audit | Tenant user reads tenant logs | Only Organization Admin tenant scope |
| ADM-1 | Platform | Tenant role calls admin organization API | Forbidden |

## Known limitations

- PostgreSQL integration tests are skipped unless `PROJECTSPHERE_TEST_DATABASE_URL` is set.
- Playwright live E2E is not guaranteed to run in CI unless services/database and Playwright configuration are provisioned.
- Audit/platform routes may not be fully represented in the checked-in OpenAPI specification.
- Organization frontend page currently includes audit-log viewing rather than the complete organization profile management
  screen depending on prior implementation state.
- A formal independent penetration/security audit and browser-console sweep have not been documented as completed.
- Docker Compose was verified locally; GitHub Actions Docker jobs build images but do not run the full Compose stack.
