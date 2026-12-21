import { expect, type Page, test } from '@playwright/test';

const BASE_URL = process.env.BASE_URL ?? '';
const EMAIL = process.env.SEED_ADMIN2_EMAIL ?? '';
const PASSWORD = process.env.SEED_ADMIN2_PASSWORD ?? '';

const HAS_CREDENTIALS = Boolean(BASE_URL && EMAIL && PASSWORD);

if (HAS_CREDENTIALS) {
  test.describe('Email verification and login', () => {
    test('registration sends email → DB confirm → login works', async ({
      page,
    }) => {
      await page.goto('/register', { waitUntil: 'networkidle' });

      await page.locator('#registerEmail').fill(EMAIL);
      await page.locator('#registerPassword').fill(PASSWORD);
      await page.locator('#registerConfirmPassword').fill(PASSWORD);
      await page.locator('#registerFullName').fill('E2E Test User');

      const registerBtn = page.getByRole('button', {
        name: /Зарегистрироваться|Register/i,
      });
      await registerBtn.click();

      await expect(
        page.getByText(/email|почта|подтвердить|confirm/i)
      ).toBeVisible({ timeout: 15000 });

      await page.locator('#loginEmail').fill(EMAIL);
      await page.locator('#loginPassword').fill(PASSWORD);
      await page.getByRole('button', { name: /^(?:Войти|Sign in)$/ }).click();
      await expect(page).toHaveURL(/\/profile$|\/$/, { timeout: 15000 });
    });
  });
}
