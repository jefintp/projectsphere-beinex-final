import { expect, test } from '@playwright/test';

const apiUrl = process.env['PROJECTSPHERE_E2E_API_URL'] ?? 'http://127.0.0.1:8080';

test('organization setup leads to team member task status and comment workflow', async ({ page, request }) => {
  const suffix = `${Date.now()}`;
  const adminEmail = `admin-${suffix}@example.test`;
  const memberEmail = `member-${suffix}@example.test`;
  const password = 'correct-horse-battery-2026';

  const register = await request.post(`${apiUrl}/api/v1/auth/register`, {
    data: {
      organization_name: `E2E Organization ${suffix}`,
      admin_name: 'E2E Admin',
      email: adminEmail,
      password,
    },
  });
  expect(register.ok()).toBeTruthy();

  const adminLogin = await request.post(`${apiUrl}/api/v1/auth/login`, {
    data: { email: adminEmail, password },
  });
  expect(adminLogin.ok()).toBeTruthy();
  const adminSession = await adminLogin.json();
  const adminHeaders = { Authorization: `Bearer ${adminSession.access_token}` };

  const memberCreate = await request.post(`${apiUrl}/api/v1/organization/users`, {
    headers: adminHeaders,
    data: {
      name: 'E2E Team Member',
      email: memberEmail,
      password,
      role_code: 'TEAM_MEMBER',
    },
  });
  expect(memberCreate.status()).toBe(201);
  const memberData = await memberCreate.json();

  const managerCreate = await request.post(`${apiUrl}/api/v1/organization/users`, {
    headers: adminHeaders,
    data: {
      name: 'E2E Project Manager',
      email: `manager-${suffix}@example.test`,
      password,
      role_code: 'PROJECT_MANAGER',
    },
  });
  expect(managerCreate.status()).toBe(201);
  const managerData = await managerCreate.json();

  const projectCreate = await request.post(`${apiUrl}/api/v1/projects`, {
    headers: adminHeaders,
    data: {
      name: `E2E Project ${suffix}`,
      description: 'End-to-end project workflow',
      status: 'ACTIVE',
      priority: 'HIGH',
      project_manager_id: managerData.user.id,
    },
  });
  expect(projectCreate.status()).toBe(201);
  const projectData = await projectCreate.json();
  expect(projectData.project.priority).toBe('HIGH');

  const addMember = await request.post(`${apiUrl}/api/v1/projects/${projectData.project.id}/members`, {
    headers: adminHeaders,
    data: { user_id: memberData.user.id },
  });
  expect(addMember.status()).toBe(201);

  const taskCreate = await request.post(`${apiUrl}/api/v1/tasks`, {
    headers: adminHeaders,
    data: {
      project_id: projectData.project.id,
      title: `E2E Task ${suffix}`,
      description: 'End-to-end task workflow',
      priority: 'MEDIUM',
    },
  });
  expect(taskCreate.status()).toBe(201);
  const taskData = await taskCreate.json();

  const assign = await request.patch(`${apiUrl}/api/v1/tasks/${taskData.task.id}/assignee`, {
    headers: adminHeaders,
    data: { assigned_user_id: memberData.user.id },
  });
  expect(assign.ok()).toBeTruthy();

  await page.goto('/login');
  await page.getByLabel('Email address').fill(memberEmail);
  await page.getByLabel('Password').fill(password);
  await page.getByRole('button', { name: 'Sign in' }).click();
  await expect(page).not.toHaveURL(/login/);

  await page.getByRole('link', { name: 'Tasks', exact: true }).click();
  await expect(page).toHaveURL(/\/tasks(?:\/)?$/);
  await expect(page.getByRole('heading', { name: 'Tasks', exact: true })).toBeVisible();
  await page
    .getByRole('link', { name: `E2E Task ${suffix}` })
    .first()
    .click();
  await expect(page.getByRole('heading', { name: `E2E Task ${suffix}` })).toBeVisible();
  await page.getByLabel('Change status').selectOption('IN_PROGRESS');
  await page.getByRole('button', { name: 'Update status' }).click();
  await expect(page.getByText(/Task status updated|Status updated|in progress/i).first()).toBeVisible();

  await page.getByLabel('Add a comment').fill('E2E comment from team member');
  await page.getByRole('button', { name: 'Post comment' }).click();
  await expect(page.getByText('E2E comment from team member')).toBeVisible();
});
