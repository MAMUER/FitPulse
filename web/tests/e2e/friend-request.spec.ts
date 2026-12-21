import { expect, type Page, test } from '@playwright/test';
import { login, preparePage } from './helpers';

const BASE_URL = process.env.BASE_URL ?? '';
const USER_A_EMAIL = process.env.SEED_ADMIN2_EMAIL ?? process.env.SEED_ADMIN_EMAIL ?? '';
const USER_A_PASSWORD = process.env.SEED_ADMIN2_PASSWORD ?? process.env.SEED_ADMIN_PASSWORD ?? '';
const USER_B_EMAIL = process.env.SEED_ADMIN_EMAIL ?? '';
const USER_B_PASSWORD = process.env.SEED_ADMIN_PASSWORD ?? '';
const USER_B_QUERY = process.env.SEED_ADMIN_EMAIL?.split('@')[0] ?? '';

const HAS_TWO_USERS = Boolean(BASE_URL && USER_A_EMAIL && USER_A_PASSWORD && USER_B_EMAIL && USER_B_PASSWORD && USER_B_QUERY);

async function logout(page: Page) {
  await page.goto('/profile', { waitUntil: 'networkidle' });
  const logoutBtn = page.getByRole('button', { name: /Выйти из аккаунта|Logout/i });
  if (await logoutBtn.isVisible().catch(() => false)) {
    await logoutBtn.click();
    await page.waitForURL((url) => url.pathname.includes('/login'), { timeout: 15000 }).catch(() => {});
  }
}

if (HAS_TWO_USERS) {
  test.describe('Friend requests (notifications)', () => {
    test('user A sends request, user B sees notification and can accept/decline', async ({ browser }) => {
      const contextA = await browser.newContext({ baseURL: BASE_URL, ignoreHTTPSErrors: process.env.PLAYWRIGHT_IGNORE_HTTPS_ERRORS === 'true' });
      const contextB = await browser.newContext({ baseURL: BASE_URL, ignoreHTTPSErrors: process.env.PLAYWRIGHT_IGNORE_HTTPS_ERRORS === 'true' });
      const pageA = await contextA.newPage();
      const pageB = await contextB.newPage();
      await preparePage(pageA);
      await preparePage(pageB);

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

      await pageA.goto('/profile', { waitUntil: 'networkidle' });
      await pageA.getByRole('button', { name: /Добавить|Add/i }).first().click();
      const search = pageA.getByLabel(/Поиск по имени|Search by name/i);
      await expect(search).toBeVisible();
      await search.fill(USER_B_QUERY);
      const addBtn = pageA.getByRole('button', { name: /^Добавить$|^Add$/i }).last();
      await addBtn.waitFor({ state: 'visible', timeout: 15000 });
      await expect(addBtn).toBeVisible({ timeout: 15000 });
      const [sendResp] = await Promise.all([
        pageA.waitForResponse((r) => r.url().includes('/api/v1/friends/request') && r.request().method() === 'POST', { timeout: 15000 }),
        addBtn.click(),
      ]);
      expect(sendResp.ok()).toBeTruthy();

      await pageB.goto('/profile', { waitUntil: 'networkidle' });
      await pageB.waitForResponse((r) => r.url().includes('/api/v1/friends/requests') && r.request().method() === 'GET', { timeout: 15000 }).catch(() => null);
      const requestsHeading = pageB.getByRole('heading', { name: /Заявки в друзья|Friend requests/i });
      await expect(requestsHeading).toBeVisible({ timeout: 15000 });

      const acceptBtn = pageB.getByRole('button', { name: /Принять|Accept/i }).first();
      await expect(acceptBtn).toBeVisible();
      const [respondResp] = await Promise.all([
        pageB.waitForResponse((r) => r.url().includes('/api/v1/friends/respond') && r.request().method() === 'POST', { timeout: 15000 }),
        acceptBtn.click(),
      ]);
      expect(respondResp.ok()).toBeTruthy();
      await pageB.waitForResponse((r) => r.url().includes('/api/v1/friends') && r.request().method() === 'GET', { timeout: 15000 }).catch(() => null);

      await expect(pageB.locator('.friends-grid')).toContainText(new RegExp(USER_B_QUERY.split(/[\s@._-]/)[0] || USER_A_EMAIL.split('@')[0], 'i'), { timeout: 15000 });

      await pageA.goto('/profile', { waitUntil: 'networkidle' });
      await pageA.getByRole('button', { name: /Добавить|Add/i }).first().click();
      await pageA.getByLabel(/Поиск по имени|Search by name/i).fill(USER_B_QUERY);
      const addBtn2 = pageA.getByRole('button', { name: /^Добавить$|^Add$/i }).last();
      await addBtn2.waitFor({ state: 'visible', timeout: 5000 });
      if (await addBtn2.isVisible().catch(() => false)) {
        await addBtn2.click();
        await pageB.goto('/profile', { waitUntil: 'networkidle' });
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
}
