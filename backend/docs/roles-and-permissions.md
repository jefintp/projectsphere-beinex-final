# Roles and tenant user provisioning

The role set is fixed in the backend. A valid JWT authenticates a user; it does not grant access to tenant data by itself.
Tenant identity comes from the authenticated membership, and project/task operations also check access to the target
resource.

| Role | Scope | Allowed responsibilities |
|---|---|---|
| `SUPER_ADMIN` | Platform | View platform organization metrics; register organizations and their first Organization Admin; activate or deactivate organizations. No implicit access to tenant users, projects, tasks, files, or reports. |
| `ORGANIZATION_ADMIN` | One tenant membership | Manage organization profile and users/roles; manage tenant projects and project members; create, update, assign, and manage tenant tasks; view organization dashboard/activity; access tenant notifications, comments, and task attachments subject to resource authorization. |
| `PROJECT_MANAGER` | One tenant membership plus authorized project scope | Create and manage projects and memberships; create, update, assign, and manage tasks in authorized projects; view project/task metrics; access authorized comments, attachments, and notifications. Cannot manage organization users or platform organizations. |
| `TEAM_MEMBER` | One tenant membership plus active project membership | View projects they belong to; view assigned work; perform permitted task-status transitions; comment on and upload attachments to tasks they are authorized to access; view relevant notifications. Cannot create/manage projects or edit task details/assignments. |

Super Admin support access to business records is not implemented. Tenant and resource authorization must remain enforced
by the backend even when the frontend hides actions.

## Provisioning a tenant user

1. A tenant is registered by the public organization registration flow or by a Super Admin using platform provisioning.
   Both flows create the initial Organization Admin and tenant roles transactionally.
2. An Organization Admin creates each additional account by supplying the person's name, email, initial password, and
   tenant role. The API hashes the password and creates a tenant membership; the browser cannot select a tenant ID.
3. The user signs in through the common login page. The backend resolves the user's active tenant membership and role.
4. An authenticated user can voluntarily change their password by providing the current and new password.

Email invitations and forgotten-password recovery by email are not implemented. Until that flow exists, initial passwords
must be communicated using an approved secure channel and should be changed by the account holder after login.

## Role enforcement tests

Project/task management service tests cover each built-in role and verify that Super Admins, Team Members, and principals
without tenant context cannot use tenant management operations. Resource access and tenant scoping are checked separately
by the authorization and repository tests.
