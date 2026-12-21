# AGENTS.md — ProjectSphere

## 1. Project Overview

ProjectSphere is a multi-tenant team and resource management SaaS application.

### Required stack
- Frontend: Angular 22, TypeScript, SCSS
- Backend: Go, Gin, Ent ORM
- Database: PostgreSQL
- Authentication: JWT
- Authorization: Role-Based Access Control (RBAC)
- Tooling: ESLint, angular-eslint, Prettier, Go tooling
- Delivery: Docker, Docker Compose, GitHub Actions

Build a functional application, not a collection of static UI screens. Prioritize secure tenant isolation, backend authorization, and working end-to-end flows.

## 2. Core Product Roles

- `SUPER_ADMIN`: manages platform-level tenant registration and tenant activation/deactivation. Does not automatically have unrestricted access to tenant business records.
- `ORGANIZATION_ADMIN`: manages the organization's profile, users, roles, and permissions.
- `PROJECT_MANAGER`: creates and manages projects, project membership, tasks, assignments, and progress.
- `TEAM_MEMBER`: views assigned work, updates permitted task fields, comments, and uploads deliverables.

All roles use the same login entry point. The backend determines the authenticated user's role; the frontend must not let users choose a role or tenant to gain access.

## 3. Non-Negotiable Security Rules

1. Enforce tenant isolation in the backend for every tenant-owned resource and operation.
2. Derive tenant identity from the authenticated server-side identity/context, never trust a tenant ID supplied by the browser.
3. Verify both role permission and resource ownership. A valid JWT alone does not authorize access to every resource.
4. Apply tenant scoping to reads, updates, deletes, list queries, counts, search, exports, and nested resources.
5. Do not expose passwords, password hashes, secrets, or sensitive token data in API responses or logs.
6. Hash passwords with a suitable password-hashing algorithm (bcrypt is acceptable); never store plaintext passwords.
7. Validate inputs on the server. Frontend validation improves UX but is not a security boundary.
8. Use parameterized ORM/database operations; do not construct unsafe SQL from user input.
9. Return appropriate HTTP status codes without leaking internal errors.
10. A Super Admin must not gain implicit unrestricted access to tenant business data. Any support access must be explicitly authorized and audited.

## 4. Architecture

### Backend
Use layered architecture and keep responsibilities separate:

- `handlers`: HTTP concerns only — parse input, call services, map results to responses.
- `services`: business rules, authorization decisions that require business context, and orchestration.
- `repositories`: database access and tenant-scoped queries.
- `dto`: request and response types; do not expose Ent entities directly as public API contracts.
- `middleware`: authentication, request context, role checks, error handling, logging.
- `routes`: route registration and middleware composition.
- `config`: environment-based configuration.

Handlers must not contain business logic or direct database queries. Avoid circular dependencies.

### Frontend
Use feature-based architecture, with shared UI components organized using Atomic Design where it adds value.

Suggested structure (adapt to Angular CLI conventions):

```text
src/app/
  core/
    guards/
    interceptors/
    services/
  shared/
    components/
      atoms/
      molecules/
      organisms/
    directives/
    pipes/
    utils/
  layouts/
    auth-layout/
    admin-layout/
    tenant-layout/
  features/
    auth/
    admin/
    organization/
    dashboard/
    projects/
    tasks/
  app.routes.ts
```

- `core`: singleton application infrastructure, authentication, guards, interceptors, and global services.
- `shared`: reusable UI and utilities that are not owned by one business feature.
- `layouts`: reusable page shells and navigation arrangements.
- `features`: business-specific screens, components, models, and API services.
- Keep feature-specific components inside their feature; do not put business workflows in `shared`.

## 5. Angular Component Design and Atomic Design

Use Atomic Design selectively:

- **Atoms:** buttons, inputs, labels, badges, icons.
- **Molecules:** form fields, search bars, pagination controls, filter controls.
- **Organisms:** sidebars, navbars, reusable data tables, composed form sections.
- **Templates/layouts:** page shells and structural layouts.
- **Pages:** route-level screens that compose feature components.

Rules:
- Do not force every component into an Atomic Design category.
- Keep components focused on one responsibility.
- Prefer composition over large components.
- Keep generic shared components independent of feature-specific business rules.
- Avoid premature abstraction; extract a component when it is genuinely reused or meaningfully simplifies a screen.
- Route-level pages coordinate feature components and services; they should not become large all-in-one components.

## 6. Naming Conventions

### Angular / TypeScript
- Use descriptive `PascalCase` class, interface, type, and enum names.
- Use `camelCase` for variables, methods, and properties.
- Use `kebab-case` for folders and component selectors.
- Prefix shared component selectors with `app-`.
- Use descriptive names: `ProjectTable`, `CreateTaskDialog`, `ProjectSummaryCard`; avoid vague names such as `Data`, `Common`, `Thing`, or `Component1`.
- Follow Angular CLI file naming conventions, for example:
  - `project-card.component.ts`
  - `project-card.component.html`
  - `project-card.component.scss`
  - `project-card.component.spec.ts`
- Use `.service.ts`, `.guard.ts`, `.interceptor.ts`, `.pipe.ts`, and `.directive.ts` suffixes consistently.
- Use `interface` or `type` names that describe API/domain meaning, e.g. `Project`, `CreateProjectRequest`, `PaginatedResponse<T>`.

### Go
- Use idiomatic Go naming: short `MixedCaps` identifiers, no underscores in Go identifiers.
- Keep package names short, lowercase, and meaningful.
- Export only identifiers needed outside a package.
- Name files with lowercase words and underscores only when useful.
- Wrap errors with context; do not silently discard errors.

## 7. Angular Engineering Standards

- Use standalone components and lazy-loaded feature routes.
- Use typed models for API request and response data.
- Use Reactive Forms for forms with meaningful validation or dynamic controls.
- Use Angular services for API communication and reusable business logic.
- Use `HttpClient`; centralize JWT attachment and common HTTP error handling in interceptors.
- Use route guards for navigation UX, but always enforce authorization in the backend too.
- Use Signals for suitable local/shared reactive state and derived state (`computed`).
- Use RxJS for asynchronous streams, HTTP composition, and event streams where appropriate.
- Do not introduce React-style custom hooks in Angular. Use Angular services, signals, RxJS, lifecycle APIs, or pure utility functions as appropriate.
- Use lifecycle hooks only when needed; do not add empty lifecycle methods.
- Prefer `takeUntilDestroyed()` for subscription cleanup when a subscription needs explicit lifecycle-bound cleanup.
- Avoid direct DOM manipulation. Prefer template bindings and Angular APIs.
- Include loading, error, empty, and success states for important screens.
- Build responsive layouts for desktop, tablet, and mobile.
- Avoid storing sensitive authentication tokens in insecure locations. Choose and document the token storage strategy; account for the security trade-offs. Never treat client-side storage as trusted authorization data.

## 8. TypeScript, ESLint, and Prettier

Use `angular-eslint` with the Angular project's generated flat ESLint configuration. Preserve the recommended Angular and TypeScript configurations; extend them rather than replacing them blindly.

Recommended quality rules:
- Treat explicit `any` as an error; use precise types or `unknown` and narrow it.
- Treat unused variables/imports as errors, with a documented underscore convention for intentionally unused parameters.
- Prefer type-only imports when importing types.
- Avoid unnecessary non-null assertions and unsafe type assertions.
- Warn on `console` usage; remove debug logging from production code.
- Keep functions focused and avoid excessive complexity or nesting.
- Use consistent Angular selector and class suffix rules from `angular-eslint`.

Suggested project conventions (not universal laws; apply judgment):
- Preferred maximum line width: 120 characters.
- Warn when cyclomatic complexity exceeds 10.
- Keep functions reasonably small; split them when responsibilities become unclear.
- Avoid excessive function parameters; use an options object or DTO when appropriate.

Prettier suggested configuration:
- Single quotes
- Semicolons
- Two-space indentation
- 120-character print width
- Trailing commas where supported

Use `eslint-config-prettier` to avoid conflicting formatting rules. ESLint checks code quality; Prettier formats code; the TypeScript compiler checks types. Do not expect one tool to replace the others.

Before committing, run the available lint, formatting, test, and build checks. Do not claim a check passed unless it was actually run.

## 9. Reusable Logic: Services, Signals, RxJS, and Lifecycle

Do not create abstractions just to increase the number of files.

- Use services for shared business logic, API access, and shared application state.
- Use Signals for state that benefits from synchronous reactive reads and derived values.
- Use `computed` for derived state; use `effect` only for synchronizing side effects, not as a default replacement for ordinary derivation.
- Use RxJS for asynchronous streams and operators such as cancellation, combination, and transformation.
- Use pure utility functions for stateless calculations and formatting.
- Use Angular lifecycle hooks only when a lifecycle event is actually needed.
- Do not create React-style custom hooks. Angular does not use React Hooks; its reusable patterns are services, DI, signals, RxJS, lifecycle hooks, and utility functions.

## 10. Backend Go Standards

- Use Gin for HTTP routing, handlers, and middleware.
- Use Ent schemas as the source of truth for entity definitions and relationships.
- Use PostgreSQL constraints, foreign keys, indexes, and transactions where appropriate.
- Keep handlers thin and business rules in services.
- Keep database access in repositories and ensure tenant scoping is explicit.
- Validate request DTOs and map them to domain/Ent operations deliberately.
- Use context cancellation and pass request contexts through service/repository calls.
- Centralize error-to-HTTP mapping; do not expose stack traces or raw database errors.
- Use structured logging and environment-based configuration.
- Provide a health endpoint (for example, `/health`).
- Document REST/JSON APIs using OpenAPI/Swagger.
- Use database transactions for multi-step operations that must succeed or fail together.
- Avoid global mutable state where dependency injection or explicit dependencies are clearer.

## 11. Database and Tenant Model

Default proposed model: shared PostgreSQL database and shared schema, with a `tenant_id` on tenant-owned records. Confirm ownership and exceptions during schema design.

- Define explicit Ent edges and foreign-key relationships.
- Add unique constraints and indexes based on actual access patterns.
- Decide which tables are platform-level and which are tenant-owned.
- Ensure tenant-owned child records cannot be attached to a parent from another tenant.
- Enforce tenant scoping in repository/service operations, not only in UI filters.
- Test cross-tenant read, update, delete, list, and nested-resource access.
- Use migrations and keep schema changes reproducible.
- Never rely on manually created local database state.

## 12. API and UX Conventions

- Use RESTful resource naming and consistent JSON response shapes.
- Use correct status codes (e.g. 200, 201, 204, 400, 401, 403, 404, 409, 422, 500 as appropriate).
- Validate pagination limits and sorting/filter fields.
- Implement search, filtering, sorting, and pagination for important lists where time permits.
- Keep API errors understandable to users without exposing internals.
- Provide loading, empty, success, and error states in Angular.
- Do not hardcode dashboard metrics when they are required to reflect database records.

## 13. Testing Requirements

Prioritize tests for security and core workflows.

### Backend
- Unit-test core service/business logic.
- Integration-test important API endpoints.
- Test authentication failures and invalid tokens.
- Test role permissions for each protected operation.
- Test tenant isolation, including cross-tenant access attempts.
- Test validation and not-found cases.

### Frontend
- Test important components and form validation.
- Test authentication/role-based navigation behavior.
- Test API service behavior where useful.

### End-to-end
Cover at least one core workflow, such as:
login → create project → add project member → create task → assign task → update task status.

Tests must assert meaningful outcomes. Do not weaken or delete a valid test merely to make the suite pass.

## 14. Docker and CI/CD

Docker and GitHub Actions may be added after the core application works, but prepare for them from the beginning:

- Keep configuration in environment variables.
- Keep dependency manifests and lock files committed.
- Provide reproducible database migrations.
- Ensure the application starts with documented commands.
- Do not commit secrets or real `.env` files.

At delivery stage:
- Provide frontend and backend Dockerfiles.
- Provide Docker Compose for the application and PostgreSQL.
- Add a GitHub Actions workflow to install dependencies, lint, test, and build frontend/backend.
- Ensure CI fails when tests or builds fail.
- Test the Docker Compose setup from a clean state if time permits.

Do not spend the first development hours debugging containers before the local application works. Commit and push meaningful changes throughout development; do not postpone Git usage until the end.

## 15. Documentation and Delivery

Maintain:
- README with prerequisites, environment variables, database setup, migrations, run/test commands.
- ER diagram.
- Application architecture diagram.
- API documentation.
- Test cases/results.
- Screenshots of completed modules.
- A 5–10 minute demonstration covering the main workflow and security behavior.

Use meaningful, focused Git commits. Never claim a feature, test, security property, or deployment works unless it has been verified.

## 16. Two-Day Assessment Priorities

When time is constrained, prioritize in this order:

1. Database model and migrations.
2. Authentication and JWT.
3. Backend RBAC and tenant isolation.
4. Project and task APIs.
5. Angular login and role-aware layouts.
6. Project and task UI integrated with real APIs.
7. Organization/user management and dashboards.
8. Comments and audit/activity history.
9. Tests, especially tenant isolation and RBAC.
10. Docker, GitHub Actions, documentation, screenshots, and demo.

Prefer a smaller, secure, working end-to-end feature set over many incomplete screens. Do not silently omit a required feature; document any simplification or incomplete item honestly.

## UI Design System & Visual Standards

- Maintain a consistent visual identity throughout ProjectSphere.
- Use a centralized colour palette defined in global SCSS design tokens.
- Never hardcode arbitrary colours inside individual components.
- Use semantic colour tokens for success, warning, error and information states.
- Maintain consistent typography, spacing, border radius, shadows and component styling.
- Use consistent hover, focus, active and disabled states.
- Ensure sufficient colour contrast and keyboard accessibility.
- Prefer reusable design tokens over duplicated styles.
- Keep the UI clean, modern, professional and suitable for an enterprise SaaS application.
- All new components must follow the existing design system.
- Do not introduce new colours without checking existing design tokens.
