# Instructions

- Following Playwright test failed.
- Explain why, be concise, respect Playwright best practices.
- Provide a snippet of code with the fix, if possible.

# Test info

- Name: project-task-workflow.spec.ts >> organization setup leads to team member task status and comment workflow
- Location: e2e\project-task-workflow.spec.ts:5:1

# Error details

```
Error: apiRequestContext.post: connect ECONNREFUSED 127.0.0.1:8080
Call log:
  - → POST http://127.0.0.1:8080/api/v1/auth/register
    - user-agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/161.0.8219.4 Safari/537.36
    - accept: */*
    - accept-encoding: gzip,deflate,br
    - content-type: application/json
    - content-length: 162

```

# Test source

```ts
  1  | import { expect, test } from '@playwright/test';
  2  | 
  3  | const apiUrl = process.env['PROJECTSPHERE_E2E_API_URL'] ?? 'http://127.0.0.1:8080';
  4  | 
  5  | test('organization setup leads to team member task status and comment workflow', async ({ page, request }) => {
  6  |   const suffix = `${Date.now()}`;
  7  |   const adminEmail = `admin-${suffix}@example.test`;
  8  |   const memberEmail = `member-${suffix}@example.test`;
  9  |   const password = 'correct-horse-battery-2026';
  10 | 
> 11 |   const register = await request.post(`${apiUrl}/api/v1/auth/register`, {
     |                                  ^ Error: apiRequestContext.post: connect ECONNREFUSED 127.0.0.1:8080
  12 |     data: {
  13 |       organization_name: `E2E Organization ${suffix}`,
  14 |       admin_name: 'E2E Admin',
  15 |       email: adminEmail,
  16 |       password,
  17 |     },
  18 |   });
  19 |   expect(register.ok()).toBeTruthy();
  20 | 
  21 |   const adminLogin = await request.post(`${apiUrl}/api/v1/auth/login`, {
  22 |     data: { email: adminEmail, password },
  23 |   });
  24 |   expect(adminLogin.ok()).toBeTruthy();
  25 |   const adminSession = await adminLogin.json();
  26 |   const adminHeaders = { Authorization: `Bearer ${adminSession.access_token}` };
  27 | 
  28 |   const memberCreate = await request.post(`${apiUrl}/api/v1/organization/users`, {
  29 |     headers: adminHeaders,
  30 |     data: {
  31 |       name: 'E2E Team Member',
  32 |       email: memberEmail,
  33 |       password,
  34 |       role_code: 'TEAM_MEMBER',
  35 |     },
  36 |   });
  37 |   expect(memberCreate.status()).toBe(201);
  38 |   const memberData = await memberCreate.json();
  39 | 
  40 |   const projectCreate = await request.post(`${apiUrl}/api/v1/projects`, {
  41 |     headers: adminHeaders,
  42 |     data: { name: `E2E Project ${suffix}`, description: 'End-to-end project workflow', status: 'ACTIVE' },
  43 |   });
  44 |   expect(projectCreate.status()).toBe(201);
  45 |   const projectData = await projectCreate.json();
  46 | 
  47 |   const addMember = await request.post(`${apiUrl}/api/v1/projects/${projectData.project.id}/members`, {
  48 |     headers: adminHeaders,
  49 |     data: { user_id: memberData.user.id },
  50 |   });
  51 |   expect(addMember.status()).toBe(201);
  52 | 
  53 |   const taskCreate = await request.post(`${apiUrl}/api/v1/tasks`, {
  54 |     headers: adminHeaders,
  55 |     data: {
  56 |       project_id: projectData.project.id,
  57 |       title: `E2E Task ${suffix}`,
  58 |       description: 'End-to-end task workflow',
  59 |       priority: 'MEDIUM',
  60 |     },
  61 |   });
  62 |   expect(taskCreate.status()).toBe(201);
  63 |   const taskData = await taskCreate.json();
  64 | 
  65 |   const assign = await request.patch(`${apiUrl}/api/v1/tasks/${taskData.task.id}/assignee`, {
  66 |     headers: adminHeaders,
  67 |     data: { assigned_user_id: memberData.user.id },
  68 |   });
  69 |   expect(assign.ok()).toBeTruthy();
  70 | 
  71 |   await page.goto('/login');
  72 |   await page.getByLabel('Email address').fill(memberEmail);
  73 |   await page.getByLabel('Password').fill(password);
  74 |   await page.getByRole('button', { name: 'Sign in' }).click();
  75 |   await expect(page).not.toHaveURL(/login/);
  76 | 
  77 |   await page.goto(`/tasks/${taskData.task.id}`);
  78 |   await expect(page.getByRole('heading', { name: `E2E Task ${suffix}` })).toBeVisible();
  79 |   await page.getByLabel('Change status').selectOption('IN_PROGRESS');
  80 |   await page.getByRole('button', { name: 'Update status' }).click();
  81 |   await expect(page.getByText(/Task status updated|Status updated|in progress/i).first()).toBeVisible();
  82 | 
  83 |   await page.getByLabel('Add a comment').fill('E2E comment from team member');
  84 |   await page.getByRole('button', { name: 'Post comment' }).click();
  85 |   await expect(page.getByText('E2E comment from team member')).toBeVisible();
  86 | });
  87 | 
```