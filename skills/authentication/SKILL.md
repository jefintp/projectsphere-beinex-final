# Skill: Authentication, RBAC, and Tenant Isolation

## Purpose
Implement secure shared login and role-based access for Super Admin, Organization Admin, Project Manager, and Team Member.

## Core principles
- One login flow; the backend determines the authenticated user's identity, role, and tenant.
- The client cannot choose or elevate its role.
- The client cannot choose another tenant as its security context.
- Frontend guards improve navigation but never replace backend authorization.
- Tenant isolation applies to every tenant-owned resource and operation.

## Authentication workflow
1. Define the user identity and tenant relationship.
2. Hash passwords before persistence.
3. Validate credentials without revealing whether an email exists.
4. Issue a signed, time-limited JWT with only necessary claims.
5. Verify signature and expiry on every protected request.
6. Build a trusted request identity from verified claims and server-side data.
7. Support logout/token invalidation according to the selected token strategy.
8. Return only safe profile and permission information to the frontend.

## Authorization workflow
For each endpoint:
1. Is the request authenticated?
2. Which role is allowed?
3. Which tenant owns the requested resource?
4. Does the user belong to that tenant?
5. Does the user have access to this specific project/task/document?
6. Is this action allowed in the resource's current state?

Enforce checks in backend middleware and service/repository logic as appropriate.

## Role intent
- Super Admin: platform and tenant administration; no unrestricted automatic access to tenant business records.
- Organization Admin: manage organization profile, users, roles, and permissions within their tenant.
- Project Manager: manage projects, project members, tasks, and project progress within authorized scope.
- Team Member: view assigned work, update permitted task fields/status, comment, and upload deliverables.

Treat these as starting role capabilities; confirm exact endpoint permissions against the assessment and implemented permission model.

## Tenant isolation checklist
- Tenant ID comes from verified identity/server-side membership, not request body/query parameters.
- Every tenant-owned query is scoped to the trusted tenant.
- Reads, updates, deletes, downloads, and nested resources are checked.
- Cross-tenant IDs return a safe not-found or forbidden response according to the API policy.
- Background jobs and file access preserve tenant context.
- Tests attempt access using IDs belonging to another tenant.

## Support access
Any Super Admin support access to tenant business data must be explicitly authorized, scoped, time-bound if appropriate, and audited. Do not implement a hidden bypass.

## Required tests
- Missing, malformed, expired, and invalid JWT.
- Password verification.
- Role denied/allowed cases.
- User from tenant A attempts to access tenant B resources.
- User attempts to modify role or tenant claims through request payload.
- Object-level access to projects, tasks, comments, and files.
