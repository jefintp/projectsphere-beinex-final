# Skill: Project Planning

## Purpose
Plan ProjectSphere work in small, verifiable increments. Keep the two-day assessment deadline in mind and prioritize working, demonstrable requirements over optional polish.

## Before changing code
1. Read the root `AGENTS.md`.
2. Inspect the existing repository structure and current implementation.
3. Identify the user story, affected frontend/backend areas, API contracts, and data changes.
4. Break the work into small steps with acceptance criteria.
5. Check whether the task affects tenant isolation, authorization, or existing data.

## Planning workflow
1. Restate the requirement in implementation terms.
2. Identify roles allowed to perform the action.
3. Identify tenant scope and ownership rules.
4. Define request/response DTOs and validation.
5. Define database changes and migration needs.
6. Define API endpoints and error cases.
7. Define frontend screens, states, and navigation changes.
8. Define tests and manual verification steps.
9. Implement the smallest complete vertical slice.
10. Update README/API documentation where relevant.

## Priority order
1. Authentication, authorization, and tenant isolation.
2. Tenant and user management.
3. Project and task workflows.
4. Frontend integration and usability.
5. Tests and security checks.
6. Docker, CI, documentation, and demo polish.

## Definition of done
- Acceptance criteria are met.
- Tenant and role checks happen on the backend.
- Validation and useful error states exist.
- Relevant tests pass.
- No secrets are committed.
- Documentation is updated when behavior or setup changes.
