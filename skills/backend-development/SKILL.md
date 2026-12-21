# Skill: Go Backend Development

## Purpose
Implement ProjectSphere APIs in Go using Gin, Ent, PostgreSQL, and a layered architecture.

## First steps
1. Read root `AGENTS.md`.
2. Inspect `go.mod`, existing package layout, Ent schema, configuration, and routes.
3. Follow the repository's current conventions.
4. Confirm the API contract and database impact before coding.

## Layer responsibilities
- `handlers/`: HTTP concerns, parse input, call services, write responses.
- `services/`: business rules, authorization decisions, orchestration, transactions.
- `repositories/`: persistence operations and Ent queries.
- `dto/`: request and response shapes.
- `middleware/`: authentication, tenant context, request IDs, logging, recovery.
- `routes/`: route registration and middleware composition.
Keep business rules out of handlers and SQL/Ent details out of handlers.

## Endpoint workflow
1. Define method, path, role access, tenant scope, request DTO, response DTO, and status codes.
2. Add validation for all client-controlled input.
3. Implement repository operations with tenant-scoped queries.
4. Implement service rules and authorization checks.
5. Implement a thin Gin handler.
6. Register route with required middleware.
7. Add success, validation, unauthorized, forbidden, not-found, and conflict tests as relevant.
8. Update API documentation.

## Security rules
- Hash passwords with a suitable password-hashing algorithm; never store plaintext.
- Verify JWT signature, expiry, issuer/audience if configured, and required claims.
- Derive user identity, role, and tenant context from verified server-side identity data.
- Never trust `tenant_id`, `role`, `user_id`, or ownership values supplied by the client without authorization checks.
- Scope every tenant-owned read, update, and delete by the authenticated tenant.
- Check object-level permissions, not just route-level roles.
- Use parameterized Ent queries; never concatenate untrusted input into SQL.
- Do not expose secrets, password hashes, tokens, or internal errors in responses.
- Super Admin access to tenant business records must follow the assessment's explicit support-access rules.

## Transactions and errors
Use transactions for multi-step operations that must succeed or fail together.
Return consistent JSON error structures and appropriate HTTP status codes.
Log diagnostic details server-side without leaking sensitive data to clients.
Use context cancellation and timeouts for request-bound work.

## Quality
- Keep functions focused and packages cohesive.
- Wrap errors with useful context.
- Avoid global mutable state.
- Validate pagination limits and sorting fields against allowlists.
- Add indexes and database constraints for frequently queried and integrity-critical fields.
- Run `gofmt`, tests, and the configured linter.

## Completion checklist
- Tenant isolation is enforced in repository/service logic.
- Role and object-level authorization are tested.
- Input is validated.
- Transactions are used where needed.
- Tests pass and API docs are updated.
