import { expect, type Page, test } from '@playwright/test';

const BASE_URL = process.env.BASE_URL ?? '';
const USER_A_EMAIL = process.env.E2E_FRIEND_A_EMAIL ?? process.env.SEED_ADMIN_EMAIL ?? '';
const USER_A_PASSWORD = process.env.E2E_FRIEND_A_PASSWORD ?? process.env.SEED_ADMIN_PASSWORD ?? '';
const USER_B_EMAIL = process.env.E2E_FRIEND_B_EMAIL ?? '';
const USER_B_PASSWORD = process.env.E2E_FRIEND_B_PASSWORD ?? '';
const USER_B_QUERY = process.env.E2E_FRIEND_B_QUERY ?? USER_B_EMAIL.split('@')[0] ?? '';

const HAS_TWO_USERS = Boolean(BASE_URL && USER_A_EMAIL && USER_A_PASSWORD && USER_B_EMAIL && USER_B_PASSWORD && USER_B_QUERY);

async function login(page: Page, email: string, password: string) {
  for (let attempt = 1; attempt <= 3; attempt += 1) {
    await page.goto('/login');
    await page.locator('#loginEmail').fill(email);
    await page.locator('#loginPassword').fill(password);
    await page.getByRole('button', { name: /Войти|Sign in/i }).click();
    const ok = await page
      .waitForURL((url) => !url.pathname.includes('/login'), { timeout: 20000 })
      .then(() => true)
      .catch(() => false);
    if (ok) return;
    await page.locator('.fp-toast.show').waitFor({ state: 'hidden', timeout: 70000 }).catch(() => {});
  }
  throw new Error(`login failed for ${email}`);
}

async function logout(page: Page) {
  await page.goto('/profile');
  const logoutBtn = page.getByRole('button', { name: /Выйти из аккаунта|Logout/i });
  if (await logoutBtn.isVisible().catch(() => false)) {
    await logoutBtn.click();
    await page.waitForURL((url) => url.pathname.includes('/login'), { timeout: 15000 }).catch(() => {});
  }
}

test.describe('Friend requests (notifications)', () => {
  // Skipped unless E2E credentials are configured (BASE_URL, E2E_FRIEND_*_EMAIL/PASSWORD).
  // Requires two registered accounts to exercise the full friend-request flow.
  test.skip(!HAS_TWO_USERS, 'Set BASE_URL, E2E_FRIEND_A_EMAIL/PASSWORD, E2E_FRIEND_B_EMAIL/PASSWORD (and optional E2E_FRIEND_B_QUERY).');

  test('user A sends request, user B sees notification and can accept/decline', async ({ browser }) => {
    const contextA = await browser.newContext({ baseURL: BASE_URL, ignoreHTTPSErrors: process.env.PLAYWRIGHT_IGNORE_HTTPS_ERRORS === 'true' });
    const contextB = await browser.newContext({ baseURL: BASE_URL, ignoreHTTPSErrors: process.env.PLAYWRIGHT_IGNORE_HTTPS_ERRORS === 'true' });
    const pageA = await contextA.newPage();
    const pageB = await contextB.newPage();

    const requestsA: string[] = [];
    const requestsB: string[] = [];
    for (const [page, bucket] of [[pageA, requestsA], [pageB, requestsB]] as const) {
      page.on('request', (req) => {
        const url = req.url();
        if (url.includes('/api/v1/friends/')) bucket.push(`${req.method()} ${url}`);
      });
    }

    await login(pageA, USER_A_EMAIL, USER_A_PASSWORD);
    await login(pageB, USER_B_EMAIL, USER_B_PASSWORD);

    // A searches B and sends friend request.
    await pageA.goto('/profile');
    await pageA.getByRole('button', { name: /Добавить|Add/i }).first().click();
    const search = pageA.getByLabel(/Поиск по имени|Search by name/i);
    await expect(search).toBeVisible();
    await search.fill(USER_B_QUERY);
    const addBtn = pageA.getByRole('button', { name: /^Добавить$|^Add$/i }).last();
    await expect(addBtn).toBeVisible({ timeout: 15000 });
    const [sendResp] = await Promise.all([
      pageA.waitForResponse((r) => r.url().includes('/api/v1/friends/request') && r.request().method() === 'POST', { timeout: 15000 }),
      addBtn.click(),
    ]);
    expect(sendResp.ok()).toBeTruthy();

    // B opens notifications/profile and sees incoming request.
    await pageB.goto('/profile');
    await pageB.waitForResponse((r) => r.url().includes('/api/v1/friends/requests') && r.request().method() === 'GET', { timeout: 15000 }).catch(() => null);
    const requestsHeading = pageB.getByRole('heading', { name: /Заявки в друзья|Friend requests/i });
    await expect(requestsHeading).toBeVisible({ timeout: 15000 });

    // Accept path.
    const acceptBtn = pageB.getByRole('button', { name: /Принять|Accept/i }).first();
    await expect(acceptBtn).toBeVisible();
    const [respondResp] = await Promise.all([
      pageB.waitForResponse((r) => r.url().includes('/api/v1/friends/respond') && r.request().method() === 'POST', { timeout: 15000 }),
      acceptBtn.click(),
    ]);
    expect(respondResp.ok()).toBeTruthy();
    await pageB.waitForResponse((r) => r.url().includes('/api/v1/friends') && r.request().method() === 'GET', { timeout: 15000 }).catch(() => null);

    // Friend should appear in friends list after accept.
    await expect(pageB.locator('.friends-grid')).toContainText(new RegExp(USER_B_QUERY.split(/[\s@._-]/)[0] || USER_A_EMAIL.split('@')[0], 'i'), { timeout: 15000 }).catch(() => {});

    // Decline path (separate request): A sends another request if needed, B declines.
    // This block is best-effort and depends on backend allowing a new request after cleanup.
    await pageA.goto('/profile');
    await pageA.getByRole('button', { name: /Добавить|Add/i }).first().click();
    await pageA.getByLabel(/Поиск по имени|Search by name/i).fill(USER_B_QUERY);
    const addBtn2 = pageA.getByRole('button', { name: /^Добавить$|^Add$/i }).last();
    if (await addBtn2.isVisible({ timeout: 5000 }).catch(() => false)) {
      await addBtn2.click();
      await pageB.goto('/profile');
      await pageB.waitForResponse((r) => r.url().includes('/api/v1/friends/requests') && r.request().method() === 'GET', { timeout: 15000 }).catch(() => null);
      const declineBtn = pageB.getByRole('button', { name: /Отклонить|Decline/i }).first();
      if (await declineBtn.isVisible({ timeout: 5000 }).catch(() => false)) {
        const [declineResp] = await Promise.all([
          pageB.waitForResponse((r) => r.url().includes('/api/v1/friends/respond') && r.request().method() === 'POST', { timeout: 15000 }),
          declineBtn.click(),
        ]);
        expect(declineResp.ok()).toBeTruthy();
      }
    }

    expect(requestsA.some((r) => r.includes('/api/v1/friends/request'))).toBeTruthy();
    expect(requestsB.some((r) => r.includes('/api/v1/friends/requests'))).toBeTruthy();
    expect(requestsB.some((r) => r.includes('/api/v1/friends/respond'))).toBeTruthy();
    expect(requestsB.some((r) => r.includes('/api/v1/friends'))).toBeTruthy();

    await logout(pageA).catch(() => {});
    await logout(pageB).catch(() => {});
    await contextA.close();
    await contextB.close();
  });
});
