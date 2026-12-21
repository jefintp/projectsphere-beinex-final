# Skill: Angular Frontend Development

## Purpose
Build ProjectSphere's Angular frontend using standalone components, TypeScript, SCSS, feature-based organization, and selective Atomic Design.

## First steps
1. Read root `AGENTS.md`.
2. Inspect `package.json`, Angular version, routing, existing components, and styles.
3. Reuse established patterns before introducing new abstractions.
4. Confirm the API contract with the backend; do not invent endpoint shapes.

## Architecture
Use feature-first organization:
- `core/`: authentication state, guards, interceptors, global services.
- `shared/`: reusable UI and utilities with no feature-specific business rules.
- `layouts/`: authenticated and public shells.
- `features/`: auth, tenants/admin, organization, dashboard, projects, tasks, users.
- `models/`: shared typed contracts only when genuinely shared.

Apply Atomic Design selectively:
- Atoms: buttons, inputs, labels, badges, icons.
- Molecules: form fields, search controls, filter groups, pagination.
- Organisms: sidebar, header, data table, task board.
- Pages: feature screens composed from feature components and shared UI.

Do not force every component into an atomic category. Keep domain-specific components inside their feature.

## Component workflow
1. Decide whether the UI belongs to an existing feature or shared UI.
2. Prefer a focused standalone component with a clear responsibility.
3. Keep templates declarative; move reusable business logic to services.
4. Use `input()` / `output()` or the project's established component API consistently.
5. Use `ChangeDetectionStrategy.OnPush` where appropriate.
6. Keep components small and avoid giant page components.

## State and reusable logic
- Angular does not use React-style custom hooks.
- Use injectable services for API access and reusable business logic.
- Use Signals for local or shared synchronous UI state where appropriate.
- Use `computed()` for derived state.
- Use RxJS for asynchronous streams and event composition.
- Use `takeUntilDestroyed()` for subscription cleanup.
- Use lifecycle hooks only when a lifecycle event is actually needed.
- Avoid creating a service or abstraction for one trivial expression.

## Forms and validation
- Prefer Reactive Forms for non-trivial forms.
- Add required, format, length, and domain validation.
- Show field-level errors and preserve entered values after recoverable errors.
- Disable duplicate submission while a request is in progress.
- Never trust frontend validation as a security boundary; validate again on the backend.

## Routing and access
- Use lazy-loaded feature routes.
- Use guards for navigation experience, not as the only authorization control.
- Build navigation from the authenticated user's role/permissions.
- Do not provide tenant selection or role-switching controls that allow users to impersonate another tenant or role.
- Backend authorization remains authoritative.

## API integration
- Keep HTTP calls in feature or domain services, not scattered across components.
- Use typed request and response models.
- Use a centralized interceptor for bearer-token attachment and common HTTP handling.
- Handle 401, 403, validation errors, network errors, and server errors distinctly.
- Do not log tokens or sensitive response data.

## UI states and accessibility
Every data-driven screen should consider loading, success, empty, and error states.
Use semantic HTML, labels, keyboard-accessible controls, visible focus states, and responsive layouts.
Use consistent SCSS variables/mixins and avoid duplicated styling.

## Testing
- Unit-test important component behavior and services.
- Test validators, role-based navigation, and error handling.
- Mock HTTP dependencies with Angular's HTTP testing utilities.
- Add an end-to-end test for a critical workflow when time permits.
- Run lint, format checks, and the relevant test suite before completion.

## Completion checklist
- Responsive layout works at expected screen sizes.
- Loading/empty/error states are present.
- No `any` unless justified and documented.
- No duplicated API logic.
- No secrets or tokens in source control.
- Tests and lint pass.
