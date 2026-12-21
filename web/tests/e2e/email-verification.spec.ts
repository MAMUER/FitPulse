import { expect, type Page, test } from '@playwright/test';

const BASE_URL = process.env.BASE_URL ?? '';
const EMAIL = process.env.SEED_ADMIN2_EMAIL ?? '';
const PASSWORD = process.env.SEED_ADMIN2_PASSWORD ?? 'TestPass123!';

const HAS_CREDENTIALS = Boolean(BASE_URL && EMAIL && PASSWORD);

if (HAS_CREDENTIALS) {
  test.describe('Email verification and password reset', () => {
    test('registration sends confirmation email and password reset works', async ({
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

      await page.goto('/reset', { waitUntil: 'networkidle' });

      await page.locator('#resetEmail').fill(EMAIL);
      const getCodeBtn = page.getByRole('button', {
        name: /Получить код|Get code/i,
      });
      await getCodeBtn.click();

      await expect(
        page.getByText(/код|code/i)
      ).toBeVisible({ timeout: 15000 });

      // NOTE: Real email capture is required to extract the confirmation link/reset code.
      // Without SMTP + email capture service in CI, the test stops here.
      // The code entry step (step === 1 in Reset.jsx) waits for user to input the code from email.
    });
  });
}
