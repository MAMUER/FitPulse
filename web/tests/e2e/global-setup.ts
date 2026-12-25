import { mkdirSync } from 'node:fs';
import { dirname } from 'node:path';
import { chromium } from '@playwright/test';
import {
  ADMIN_EMAIL,
  ADMIN_PASSWORD,
  AUTH_STATE_PATH,
  HAS_AUTH,
  captchaBypassHeaders,
  login,
  preparePage,
  waitForRegisteredState,
} from './helpers';

export default async function globalSetup() {
  if (!HAS_AUTH) {
    console.log(
      '[playwright] Skipping auth state setup: BASE_URL, SEED_ADMIN_EMAIL and SEED_ADMIN_PASSWORD are not all set'
    );
    return;
  }

  const browser = await chromium.launch();
  try {
    const context = await browser.newContext({
      baseURL: process.env.BASE_URL,
      ignoreHTTPSErrors: process.env.PLAYWRIGHT_IGNORE_HTTPS_ERRORS === 'true',
      extraHTTPHeaders: captchaBypassHeaders(),
    });
    const page = await context.newPage();
    await preparePage(page);
    await login(page, ADMIN_EMAIL, ADMIN_PASSWORD);
    await page
      .locator('.bottom-nav')
      .waitFor({ state: 'visible', timeout: 45_000 });
    await waitForRegisteredState(page, 15_000);
    mkdirSync(dirname(AUTH_STATE_PATH), { recursive: true });
    await context.storageState({ path: AUTH_STATE_PATH });
    console.log(
      `[playwright] Saved authenticated storage state to ${AUTH_STATE_PATH}`
    );
    await context.close();
  } finally {
    await browser.close();
  }
}
