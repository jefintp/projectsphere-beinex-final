# Skill: API Contract and Frontend Integration

## Purpose
Keep Angular and Go aligned through explicit, typed API contracts.

## Contract-first workflow
1. Agree on endpoint path and HTTP method.
2. Define request DTO, response DTO, status codes, and error format.
3. Define authentication and role requirements.
4. Define tenant scoping and object-level authorization.
5. Document pagination, sorting, filtering, and search behavior.
6. Implement backend endpoint and tests.
7. Integrate Angular service and typed models.
8. Verify the full request/response flow.

## API conventions
Use consistent resource-oriented paths and HTTP methods.
Use predictable JSON field names.
Use consistent timestamps and timezone handling.
Use a standard error response with a machine-readable code and human-readable message.
Do not expose database entities directly if they contain internal or sensitive fields.

## Frontend integration
- Keep HTTP requests in Angular services.
- Use typed request/response interfaces.
- Centralize base URL and authentication handling.
- Model loading, success, empty, and error states.
- Handle 401 and 403 distinctly.
- Prevent duplicate submissions.
- Refresh displayed data after successful mutations.
- Do not put secrets or trusted authorization decisions in the browser.

## Verification
Check:
- Request payload matches backend DTO.
- Response shape matches frontend model.
- Validation errors map to useful form feedback.
- Pagination/filter parameters behave consistently.
- Unauthorized and forbidden responses are handled.
- Tenant context is never supplied as a trusted client-controlled value.
