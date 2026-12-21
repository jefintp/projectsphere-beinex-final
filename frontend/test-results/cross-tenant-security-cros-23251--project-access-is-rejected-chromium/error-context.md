# Instructions

- Following Playwright test failed.
- Explain why, be concise, respect Playwright best practices.
- Provide a snippet of code with the fix, if possible.

# Test info

- Name: cross-tenant-security.spec.ts >> cross-tenant project access is rejected
- Location: e2e\cross-tenant-security.spec.ts:5:1

# Error details

```
Error: apiRequestContext.post: connect ECONNREFUSED 127.0.0.1:8080
Call log:
  - → POST http://127.0.0.1:8080/api/v1/auth/register
    - user-agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/161.0.8219.4 Safari/537.36
    - accept: */*
    - accept-encoding: gzip,deflate,br
    - content-type: application/json
    - content-length: 149

```

# Test source

```ts
  1  | import { expect, test } from '@playwright/test';
  2  | 
  3  | const apiUrl = process.env['PROJECTSPHERE_E2E_API_URL'] ?? 'http://127.0.0.1:8080';
  4  | 
  5  | test('cross-tenant project access is rejected', async ({ request }) => {
  6  |   const suffix = `${Date.now()}`;
  7  |   const password = 'correct-horse-battery-2026';
  8  | 
> 9  |   const registerA = await request.post(`${apiUrl}/api/v1/auth/register`, {
     |                                   ^ Error: apiRequestContext.post: connect ECONNREFUSED 127.0.0.1:8080
  10 |     data: {
  11 |       organization_name: `E2E Org A ${suffix}`,
  12 |       admin_name: 'Admin A',
  13 |       email: `a-${suffix}@example.test`,
  14 |       password,
  15 |     },
  16 |   });
  17 |   expect(registerA.ok()).toBeTruthy();
  18 |   const registerB = await request.post(`${apiUrl}/api/v1/auth/register`, {
  19 |     data: {
  20 |       organization_name: `E2E Org B ${suffix}`,
  21 |       admin_name: 'Admin B',
  22 |       email: `b-${suffix}@example.test`,
  23 |       password,
  24 |     },
  25 |   });
  26 |   expect(registerB.ok()).toBeTruthy();
  27 | 
  28 |   const loginA = await request.post(`${apiUrl}/api/v1/auth/login`, {
  29 |     data: { email: `a-${suffix}@example.test`, password },
  30 |   });
  31 |   expect(loginA.ok()).toBeTruthy();
  32 |   const loginAData = await loginA.json();
  33 | 
  34 |   const loginB = await request.post(`${apiUrl}/api/v1/auth/login`, {
  35 |     data: { email: `b-${suffix}@example.test`, password },
  36 |   });
  37 |   expect(loginB.ok()).toBeTruthy();
  38 |   const loginBData = await loginB.json();
  39 | 
  40 |   const projectB = await request.post(`${apiUrl}/api/v1/projects`, {
  41 |     headers: { Authorization: `Bearer ${loginBData.access_token}` },
  42 |     data: { name: `Private Project ${suffix}`, description: '' },
  43 |   });
  44 |   expect(projectB.status()).toBe(201);
  45 |   const projectBData = await projectB.json();
  46 | 
  47 |   const crossTenant = await request.get(`${apiUrl}/api/v1/projects/${projectBData.project.id}`, {
  48 |     headers: { Authorization: `Bearer ${loginAData.access_token}` },
  49 |   });
  50 |   expect([403, 404]).toContain(crossTenant.status());
  51 | });
  52 | 
```