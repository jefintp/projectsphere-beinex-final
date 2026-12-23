import { expect, test } from '@playwright/test';

const apiUrl = process.env['PROJECTSPHERE_E2E_API_URL'] ?? 'http://127.0.0.1:8080';

test('cross-tenant project access is rejected', async ({ request }) => {
  const suffix = `${Date.now()}`;
  const password = 'correct-horse-battery-2026';

  const registerA = await request.post(`${apiUrl}/api/v1/auth/register`, {
    data: {
      organization_name: `E2E Org A ${suffix}`,
      admin_name: 'Admin A',
      email: `a-${suffix}@example.test`,
      password,
    },
  });
  expect(registerA.ok()).toBeTruthy();
  const registerB = await request.post(`${apiUrl}/api/v1/auth/register`, {
    data: {
      organization_name: `E2E Org B ${suffix}`,
      admin_name: 'Admin B',
      email: `b-${suffix}@example.test`,
      password,
    },
  });
  expect(registerB.ok()).toBeTruthy();

  const loginA = await request.post(`${apiUrl}/api/v1/auth/login`, {
    data: { email: `a-${suffix}@example.test`, password },
  });
  expect(loginA.ok()).toBeTruthy();
  const loginAData = await loginA.json();

  const loginB = await request.post(`${apiUrl}/api/v1/auth/login`, {
    data: { email: `b-${suffix}@example.test`, password },
  });
  expect(loginB.ok()).toBeTruthy();
  const loginBData = await loginB.json();

  const managerB = await request.post(`${apiUrl}/api/v1/organization/users`, {
    headers: { Authorization: `Bearer ${loginBData.access_token}` },
    data: {
      name: 'Project Manager B',
      email: `manager-b-${suffix}@example.test`,
      password,
      role_code: 'PROJECT_MANAGER',
    },
  });
  expect(managerB.status()).toBe(201);
  const managerBData = await managerB.json();

  const projectB = await request.post(`${apiUrl}/api/v1/projects`, {
    headers: { Authorization: `Bearer ${loginBData.access_token}` },
    data: {
      name: `Private Project ${suffix}`,
      description: '',
      project_manager_id: managerBData.user.id,
    },
  });
  expect(projectB.status()).toBe(201);
  const projectBData = await projectB.json();

  const crossTenant = await request.get(`${apiUrl}/api/v1/projects/${projectBData.project.id}`, {
    headers: { Authorization: `Bearer ${loginAData.access_token}` },
  });
  expect([403, 404]).toContain(crossTenant.status());
});
