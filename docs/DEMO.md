# 5–10 minute assessment demo

1. **Docker startup (30–60 seconds):** Show `docker compose up --build -d`, `docker compose ps`, migration logs,
   `http://localhost/health`, and the frontend.
2. **Organization registration:** Register a new organization and explain that role/tenant are server-assigned.
3. **Organization Admin login/dashboard:** Sign in and show role-specific dashboard/navigation.
4. **Create a project:** Create a project and show project details/status.
5. **Member management:** Add an organization member to the project and explain duplicate/cross-tenant prevention.
6. **Task creation/assignment:** Create a task and assign it to the project member.
7. **Team Member login:** Sign in as the assigned member, open the task, and perform a permitted status update.
8. **Comments/attachments:** Add a comment and upload/download an allowed attachment.
9. **Notifications/audit:** Show database-backed notification and relevant audit activity.
10. **Tenant isolation:** Attempt to open Organization B project/task from Organization A. Show safe rejection/not-found.
11. **Super Admin separation:** If ready, show platform organization status management and explain that Super Admin does
    not receive implicit tenant business access.
12. **CI:** Open the latest successful GitHub Actions run and show Backend, Frontend, Docker, and end-to-end jobs.

Prepare test organizations/accounts in advance for a smooth live demo. Do not expose real credentials or use production
secrets. Keep a second organization ready for tenant-isolation demonstration.
