import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import type { Page, Response } from '@playwright/test';

const E2E_DIR = dirname(fileURLToPath(import.meta.url));

export const AUTH_STATE_PATH = resolve(E2E_DIR, '../../.auth/admin.json');

export const ADMIN_EMAIL = process.env.SEED_ADMIN_EMAIL ?? '';
export const ADMIN_PASSWORD = process.env.SEED_ADMIN_PASSWORD ?? '';
export const HAS_AUTH = Boolean(
  process.env.BASE_URL && ADMIN_EMAIL && ADMIN_PASSWORD
);

export type E2EConfig = {
  name?: string;
  lang: string;
  theme: string;
  highContrast: boolean;
};

const YANDEX_OAUTH_RE = /^https:\/\/(?:[^/]*\.)?yandex\.(?:ru|com)\//;

export async function installExternalStubs(page: Page) {
  await page.route('https://challenges.cloudflare.com/**', (route) =>
    route.fulfill({
      status: 200,
      contentType: 'application/javascript',
      body: '',
    })
  );
  await page.route(YANDEX_OAUTH_RE, (route) =>
    route.fulfill({
      status: 200,
      contentType: 'text/html; charset=utf-8',
      body: '<!doctype html><html><body><h1>Yandex OAuth stub</h1></body></html>',
    })
  );
}

export async function installConsent(page: Page) {
  await page.addInitScript(() => {
    try {
      localStorage.setItem('cookie-consent', 'accepted');
    } catch {
      // Ignore storage errors on opaque origins.
    }
  });
}

export async function preparePage(page: Page) {
  await installExternalStubs(page);
  await installConsent(page);
}

export async function setupConfig(page: Page, config: E2EConfig) {
  await page.addInitScript((c: E2EConfig) => {
    try {
      if (sessionStorage.getItem('e2e-config-applied') === '1') return;
      let previous: Record<string, unknown> = {};
      try {
        const raw = localStorage.getItem('fitpulse-merged-v1');
        if (raw) {
          const parsed = JSON.parse(raw);
          if (parsed && typeof parsed === 'object') {
            previous = parsed as Record<string, unknown>;
          }
        }
      } catch {
        // Ignore malformed saved state and start from defaults.
      }
      localStorage.setItem(
        'fitpulse-merged-v1',
        JSON.stringify({
          ...previous,
          theme: c.theme,
          highContrast: c.highContrast,
          language: c.lang,
        })
      );
      sessionStorage.setItem('e2e-config-applied', '1');
    } catch {
      // Ignore storage errors on opaque origins.
    }
  }, config);
  await page.goto('/', { waitUntil: 'domcontentloaded' });
}

type LoginAttemptResult =
  | { status: 'authenticated' }
  | { status: 'retry'; error: string; delayMs?: number }
  | { status: 'fatal'; error: string };

function getRetryAfterMs(headers: Record<string, string>): number {
  const retryAfter = Number(headers['retry-after'] ?? '');
  const delayMs =
    Number.isFinite(retryAfter) && retryAfter > 0 ? retryAfter * 1000 : 15_000;
  return Math.min(delayMs, 65_000);
}

async function classifyLoginResponse(
  response: Response | null,
  email: string
): Promise<LoginAttemptResult | null> {
  if (!response) return null;
  const status = response.status();
  if (status === 429) {
    return {
      status: 'retry',
      error: 'rate limited (HTTP 429)',
      delayMs: getRetryAfterMs(response.headers()),
    };
  }
  if (status >= 500) {
    const body = await response.text().catch(() => '');
    return {
      status: 'retry',
      error: `HTTP ${status} ${body.slice(0, 200)}`,
      delayMs: 3000,
    };
  }
  if (status >= 400) {
    const body = await response.text().catch(() => '');
    return {
      status: 'fatal',
      error: `login failed for ${email}: HTTP ${status} ${body.slice(0, 200)}`,
    };
  }
  return null;
}

export async function waitForRegisteredState(
  page: Page,
  timeout: number
): Promise<void> {
  await page.waitForFunction(
    () => {
      try {
        const raw = localStorage.getItem('fitpulse-merged-v1');
        return raw !== null && JSON.parse(raw).registered === true;
      } catch {
        return false;
      }
    },
    undefined,
    { timeout }
  );
}

async function waitForLoginRedirect(page: Page): Promise<LoginAttemptResult> {
  const reachedApp = await page
    .waitForURL((url) => !url.pathname.includes('/login'), { timeout: 20_000 })
    .then(() => true)
    .catch(() => false);

  if (!reachedApp) {
    return {
      status: 'retry',
      error: `no redirect after login (url=${page.url()})`,
    };
  }

  await waitForRegisteredState(page, 10_000).catch(() => {});
  return { status: 'authenticated' };
}

async function attemptLogin(
  page: Page,
  email: string,
  password: string
): Promise<LoginAttemptResult> {
  await page.goto('/login', { waitUntil: 'domcontentloaded' });
  await page.locator('#loginEmail').waitFor({ state: 'visible' });
  await page.locator('#loginEmail').fill(email);
  await page.locator('#loginPassword').fill(password);

  const responsePromise = page
    .waitForResponse(
      (response) =>
        response.url().includes('/api/v1/login') &&
        response.request().method() === 'POST',
      { timeout: 30_000 }
    )
    .catch(() => null);

  await page.getByRole('button', { name: /^(?:Войти|Sign in)$/ }).click();
  const response = await responsePromise;

  const responseResult = await classifyLoginResponse(response, email);
  if (responseResult) return responseResult;

  return waitForLoginRedirect(page);
}

export async function login(
  page: Page,
  email: string,
  password: string,
  maxAttempts = 4
): Promise<void> {
  let lastError = 'unknown error';

  for (let attempt = 1; attempt <= maxAttempts; attempt += 1) {
    const result = await attemptLogin(page, email, password);
    if (result.status === 'authenticated') return;
    lastError = result.error;
    if (result.status === 'fatal') throw new Error(result.error);
    if (result.delayMs && attempt < maxAttempts) {
      await page.waitForTimeout(result.delayMs);
    }
  }

  throw new Error(
    `login failed for ${email} after ${maxAttempts} attempts: ${lastError}`
  );
}
