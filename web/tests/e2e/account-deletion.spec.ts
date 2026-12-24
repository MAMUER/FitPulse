import { expect, test } from '@playwright/test';
import {
  cleanupTestUsers,
  login,
  preparePage,
  registerConfirmedUser,
  userExistsInDb,
} from './helpers';

const HAS_BACKEND = Boolean(process.env.BASE_URL);

if (HAS_BACKEND) {
  test.describe('Account deletion', () => {
    test('user can delete their account and is redirected to login', async ({
      page,
      request,
    }) => {
      const user = await registerConfirmedUser(request, 'delete');
      try {
        await preparePage(page);
        await login(page, user.email, user.password);

        page.on('dialog', (dialog) => dialog.accept());

        await page.goto('/profile', { waitUntil: 'domcontentloaded' });
        const deleteButton = page.getByRole('button', {
          name: /Удалить аккаунт|Delete account/i,
        });
        await deleteButton.waitFor({ state: 'visible', timeout: 20_000 });

        const [deleteResponse] = await Promise.all([
          page.waitForResponse(
            (r) =>
              r.url().includes('/api/v1/account') &&
              r.request().method() === 'DELETE',
            { timeout: 20_000 }
          ),
          deleteButton.click(),
        ]);
        expect(deleteResponse.ok()).toBeTruthy();

        await expect(page).toHaveURL(/\/login$/, { timeout: 15_000 });
        await expect(page.locator('#loginEmail')).toBeVisible({
          timeout: 15_000,
        });

        expect(
          await page.evaluate(() =>
            localStorage.getItem('fitpulse-merged-v1')
          )
        ).toBeNull();
        expect(userExistsInDb(user.email)).toBe(false);
      } finally {
        cleanupTestUsers([user.email]);
      }
    });
  });
}
