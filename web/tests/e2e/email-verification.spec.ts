import { expect, type Response, test } from '@playwright/test';
import {
  cleanupTestUsers,
  confirmEmailInDb,
  getRetryAfterMs,
  login,
  makeTestUser,
  preparePage,
} from './helpers';

const HAS_BACKEND = Boolean(process.env.BASE_URL);

if (HAS_BACKEND) {
  test.describe('Email verification and login', () => {
    test('registration succeeds without delivered email, DB confirmation unlocks login', async ({
      page,
    }) => {
      const user = makeTestUser('verify');
      try {
        await preparePage(page);
        await page.goto('/register', { waitUntil: 'domcontentloaded' });

        await page.locator('#regName').fill(user.fullName);
        await page.locator('#regEmail').fill(user.email);
        await page.locator('#regPassword').fill(user.password);
        await page.locator('#regConfirm').fill(user.password);
        await page.locator('#regConsent').check();
        await page.locator('#regConsentSpecial').check();

        const registerButton = page.getByRole('button', {
          name: /^(?:Зарегистрироваться|Register)$/,
        });

        let response: Response | null = null;
        for (let attempt = 1; attempt <= 5; attempt += 1) {
          const [candidate] = await Promise.all([
            page.waitForResponse(
              (r) =>
                r.url().includes('/api/v1/register') &&
                r.request().method() === 'POST',
              { timeout: 30_000 }
            ),
            registerButton.click(),
          ]);
          if (candidate.status() === 429) {
            await page.waitForTimeout(getRetryAfterMs(candidate.headers()));
            continue;
          }
          response = candidate;
          break;
        }

        expect(
          response,
          'registration should succeed after honoring rate limits'
        ).not.toBeNull();
        expect(response!.ok()).toBeTruthy();
        const body = await response!.json();
        expect(body.status).toBe('ok');

        await expect(page.locator('.fp-toast')).toContainText(
          /check your email|verify your account|registration|почт|подтверд/i,
          { timeout: 10_000 }
        );
        await expect(page).toHaveURL(/\/login$/, { timeout: 15_000 });

        // No SMTP delivery is available in CI: confirm the registered account
        // the same way the confirmation link handler would update the DB.
        confirmEmailInDb(user.email);

        await login(page, user.email, user.password);
        await expect(page).not.toHaveURL(/\/login$/);
        await expect(page.locator('.bottom-nav')).toBeVisible({
          timeout: 20_000,
        });
      } finally {
        cleanupTestUsers([user.email]);
      }
    });
  });
}
