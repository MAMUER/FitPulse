import { expect, test } from '@playwright/test';
import {
  captchaBypassHeaders,
  cleanupTestUsers,
  login,
  preparePage,
  registerConfirmedUser,
  type TestUser,
} from './helpers';

const BASE_URL = process.env.BASE_URL ?? '';
const HAS_BACKEND = Boolean(BASE_URL);
const IGNORE_HTTPS = process.env.PLAYWRIGHT_IGNORE_HTTPS_ERRORS === 'true';

if (HAS_BACKEND) {
  test.describe('Friend requests (notifications)', () => {
    test('user A sends request, user B sees notification and accepts', async ({
      browser,
      request,
    }) => {
      const users: TestUser[] = [];
      let contextA: Awaited<ReturnType<typeof browser.newContext>> | null = null;
      let contextB: Awaited<ReturnType<typeof browser.newContext>> | null = null;
      try {
        const userA = await registerConfirmedUser(request, 'friend-a', {
          leaderboard: true,
        });
        users.push(userA);
        const userB = await registerConfirmedUser(request, 'friend-b', {
          leaderboard: true,
        });
        users.push(userB);

        contextA = await browser.newContext({
          baseURL: BASE_URL,
          ignoreHTTPSErrors: IGNORE_HTTPS,
          extraHTTPHeaders: captchaBypassHeaders(),
        });
        contextB = await browser.newContext({
          baseURL: BASE_URL,
          ignoreHTTPSErrors: IGNORE_HTTPS,
          extraHTTPHeaders: captchaBypassHeaders(),
        });
        const pageA = await contextA.newPage();
        const pageB = await contextB.newPage();
        await preparePage(pageA);
        await preparePage(pageB);

        const requestsA: string[] = [];
        const requestsB: string[] = [];
        for (const [page, bucket] of [
          [pageA, requestsA],
          [pageB, requestsB],
        ] as const) {
          page.on('request', (req) => {
            const url = req.url();
            if (url.includes('/api/v1/friends')) {
              bucket.push(`${req.method()} ${url}`);
            }
          });
        }

        await login(pageA, userA.email, userA.password);
        await login(pageB, userB.email, userB.password);

        await pageA.goto('/profile', { waitUntil: 'domcontentloaded' });
        await pageA
          .getByRole('button', { name: /Добавить|Add/i })
          .first()
          .click();
        const modalA = pageA.locator('dialog[open]');
        await expect(modalA).toBeVisible();

        const [searchResponse] = await Promise.all([
          pageA.waitForResponse(
            (r) =>
              r.url().includes('/api/v1/users/search') &&
              r.request().method() === 'GET',
            { timeout: 20_000 }
          ),
          modalA.locator('#friendSearch').fill(userB.displayName),
        ]);
        expect(searchResponse.ok()).toBeTruthy();
        await expect(modalA).toContainText(userB.displayName, {
          timeout: 15_000,
        });

        const addResultButton = modalA
          .getByRole('button', { name: /^Добавить$|^Add$/i })
          .first();
        await expect(addResultButton).toBeVisible({ timeout: 15_000 });
        const [sendResponse] = await Promise.all([
          pageA.waitForResponse(
            (r) =>
              r.url().includes('/api/v1/friends/request') &&
              r.request().method() === 'POST',
            { timeout: 20_000 }
          ),
          addResultButton.click(),
        ]);
        expect(sendResponse.ok()).toBeTruthy();

        const friendRequestsPromise = pageB.waitForResponse(
          (r) =>
            r.url().includes('/api/v1/friends/requests') &&
            r.request().method() === 'GET',
          { timeout: 20_000 }
        );
        await pageB.goto('/profile', { waitUntil: 'domcontentloaded' });
        await friendRequestsPromise;
        await pageB
          .getByRole('button', { name: /Добавить|Add/i })
          .first()
          .click();
        const modalB = pageB.locator('dialog[open]');
        await expect(modalB).toBeVisible();
        await expect(
          modalB.getByRole('heading', {
            name: /Заявки в друзья|Friend requests/i,
          })
        ).toBeVisible({ timeout: 15_000 });
        await expect(modalB).toContainText(userA.displayName, {
          timeout: 15_000,
        });

        const acceptButton = modalB
          .getByRole('button', { name: /^(?:Принять|Accept)$/i })
          .first();
        await expect(acceptButton).toBeVisible();
        const [respondResponse] = await Promise.all([
          pageB.waitForResponse(
            (r) =>
              /\/api\/v1\/friends\/requests\/[^/]+\/accept$/.test(r.url()) &&
              r.request().method() === 'POST',
            { timeout: 20_000 }
          ),
          acceptButton.click(),
        ]);
        expect(respondResponse.ok()).toBeTruthy();

        await expect(pageB.locator('.friends-grid')).toContainText(
          userA.displayName,
          { timeout: 15_000 }
        );

        expect(
          requestsA.some(
            (r) =>
              r.startsWith('POST ') &&
              /\/api\/v1\/friends\/request(?:\?|$)/.test(r)
          )
        ).toBeTruthy();
        expect(
          requestsB.some(
            (r) =>
              r.startsWith('GET ') &&
              /\/api\/v1\/friends\/requests(?:\?|$)/.test(r)
          )
        ).toBeTruthy();
        expect(
          requestsB.some(
            (r) =>
              r.startsWith('POST ') &&
              /\/api\/v1\/friends\/requests\/[^/]+\/accept$/.test(r)
          )
        ).toBeTruthy();
        expect(
          requestsB.some(
            (r) =>
              r.startsWith('GET ') &&
              /\/api\/v1\/friends(?:\?|$)/.test(r)
          )
        ).toBeTruthy();
      } finally {
        await contextA?.close().catch(() => {});
        await contextB?.close().catch(() => {});
        cleanupTestUsers(users.map((user) => user.email));
      }
    });
  });
}
