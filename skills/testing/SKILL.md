# Skill: Testing and Quality Assurance

## Purpose
Test ProjectSphere's critical behavior, especially authentication, authorization, tenant isolation, and core project/task workflows.

## Test planning
For each feature, identify:
- Happy path.
- Invalid input.
- Unauthenticated request.
- Authenticated but unauthorized role.
- Cross-tenant access attempt.
- Missing resource.
- Boundary and state-transition cases.

## Go backend tests
- Unit-test service/business rules.
- Test handlers for status codes and response contracts.
- Test repository behavior against a test database where practical.
- Test JWT and middleware behavior.
- Test tenant isolation with at least two tenants and users.
- Test transactions and constraint failures for critical operations.

## Angular tests
- Test component rendering and user interactions.
- Test validators and form submission.
- Test services with mocked HTTP.
- Test guards and role-based navigation.
- Test loading, empty, and error states.

## End-to-end workflow
Prioritize one demonstrable critical flow:
1. Authenticate as an organization user.
2. Create or open a project.
3. Create/assign a task.
4. Sign in as the assigned team member.
5. Update task status or add a comment.
6. Verify dashboard/list reflects the change.

## Security test scenarios
- User A cannot read/update/delete User B's tenant data.
- Team Member cannot perform admin actions.
- Project Manager cannot access projects outside authorized scope.
- Client-supplied role or tenant identifiers do not elevate access.
- File download checks the same authorization as file metadata access.

## Execution and reporting
Run relevant tests after each vertical slice, then run the full suite before submission.
Record commands, results, known limitations, and screenshots where required.
Do not claim a test passed unless it was actually executed.

## Completion checklist
- Critical positive and negative cases are covered.
- Tenant isolation tests exist.
- Test commands are documented.
- Known gaps are stated honestly.
