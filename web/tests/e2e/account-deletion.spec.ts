import { expect, type Page, test } from '@playwright/test';
import { login, preparePage } from './helpers';

const BASE_URL = process.env.BASE_URL ?? '';
const EMAIL = process.env.SEED_ADMIN2_EMAIL ?? process.env.SEED_ADMIN_EMAIL ?? '';
const PASSWORD = process.env.SEED_ADMIN2_PASSWORD ?? process.env.SEED_ADMIN_PASSWORD ?? '';

const HAS_CREDENTIALS = Boolean(BASE_URL && EMAIL && PASSWORD);

if (HAS_CREDENTIALS) {
  test.describe('Account deletion', () => {
    test('user can delete their account and is redirected to login', async ({
      page,
    }) => {
      await preparePage(page);
      await login(page, EMAIL, PASSWORD);

      await page.goto('/profile', { waitUntil: 'networkidle' });

      page.on('dialog', (dialog) => dialog.accept());

      const deleteBtn = page.getByRole('button', {
        name: /Удалить аккаунт|Delete account/i,
      });
      await deleteBtn.waitFor({ state: 'visible', timeout: 15000 });
      await deleteBtn.click();

      await expect(page).toHaveURL(/\/login$/, { timeout: 15000 });
      await expect(page.locator('#loginEmail')).toBeVisible({ timeout: 15000 });

      expect(
        await page.evaluate(() => localStorage.getItem('fitpulse-merged-v1'))
      ).toBeNull();
    });
  });
}
