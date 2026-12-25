import { spawnSync } from 'node:child_process';
import { randomBytes } from 'node:crypto';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import type { APIRequestContext, Page, Response } from '@playwright/test';

const E2E_DIR = dirname(fileURLToPath(import.meta.url));

export const AUTH_STATE_PATH = resolve(E2E_DIR, '../../.auth/admin.json');

function generateE2EPassword(): string {
  const envPassword = process.env.E2E_PASSWORD;
  if (envPassword) return envPassword;
  return randomBytes(16).toString('base64url');
}

export const E2E_PASSWORD = generateE2EPassword();

export const ADMIN_EMAIL = process.env.SEED_ADMIN_EMAIL ?? '';
export const ADMIN_PASSWORD = process.env.SEED_ADMIN_PASSWORD ?? '';
export const HAS_AUTH = Boolean(
  process.env.BASE_URL && ADMIN_EMAIL && ADMIN_PASSWORD
);

export function getCaptchaBypassToken(): string {
  return (
    process.env.CAPTCHA_BYPASS_TOKEN ||
    process.env.CAPTCHA_BYPASS_SECRET ||
    ''
  );
}

export function captchaBypassHeaders(): Record<string, string> {
  const token = getCaptchaBypassToken();
  return token ? { 'X-Captcha-Bypass': token } : {};
}

function bodyRequiresCaptcha(rawBody: string): boolean {
  if (!rawBody) return false;
  try {
    const parsed = JSON.parse(rawBody) as { captcha_required?: unknown };
    return parsed.captcha_required === true;
  } catch {
    return /"captcha_required"\s*:\s*true/.test(rawBody);
  }
}

function isCaptchaRequiredResponse(
  response: { headers: () => Record<string, string> },
  rawBody: string
): boolean {
  return (
    response.headers()['x-captcha-required'] === 'true' ||
    bodyRequiresCaptcha(rawBody)
  );
}

function captchaBypassConfiguredLabel(): string {
  return getCaptchaBypassToken() ? 'configured' : 'NOT configured';
}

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
  await page.goto('/', { waitUntil: 'networkidle' });
}

type LoginAttemptResult =
  | { status: 'authenticated' }
  | { status: 'retry'; error: string; delayMs?: number }
  | { status: 'fatal'; error: string };

export function getRetryAfterMs(
  headers: Record<string, string>,
  fallbackMs = 15_000
): number {
  const retryAfter = Number(headers['retry-after'] ?? '');
  const delayMs =
    Number.isFinite(retryAfter) && retryAfter > 0
      ? retryAfter * 1000
      : fallbackMs;
  return Math.min(delayMs, 65_000);
}

function sleep(ms: number): Promise<void> {
  return new Promise((resolvePromise) => {
    setTimeout(resolvePromise, ms);
  });
}

function uniqueSuffix(): string {
  return `${Date.now().toString(36)}-${randomBytes(3).toString('hex')}`;
}

export type TestUser = {
  email: string;
  password: string;
  fullName: string;
  displayName: string;
};

export function makeTestUser(prefix: string): TestUser {
  const suffix = uniqueSuffix();
  return {
    email: `e2e-${prefix}-${suffix}@example.com`,
    password: E2E_PASSWORD,
    fullName: `E2E ${prefix} ${suffix}`,
    displayName: `E2E ${prefix} ${suffix}`,
  };
}

type ApiResponseResult =
  | { status: 'success'; data: Record<string, unknown> }
  | { status: 'retry'; error: string; delayMs?: number }
  | { status: 'fatal'; error: string };

function classifyApiResponse(
  status: number,
  rawBody: string,
  response: { ok(): boolean; headers: () => Record<string, string> },
  path: string
): ApiResponseResult {
  if (response.ok()) {
    try {
      return {
        status: 'success',
        data: rawBody ? (JSON.parse(rawBody) as Record<string, unknown>) : {},
      };
    } catch {
      return {
        status: 'fatal',
        error: `POST ${path} returned invalid JSON (HTTP ${status}): ${rawBody.slice(0, 200)}`,
      };
    }
  }
  if (status === 429) {
    if (isCaptchaRequiredResponse(response, rawBody)) {
      return {
        status: 'fatal',
        error: `POST ${path} requires CAPTCHA/rate-limit bypass (HTTP 429, CAPTCHA_BYPASS_TOKEN ${captchaBypassConfiguredLabel()}): ${rawBody.slice(0, 240)}`,
      };
    }
    return {
      status: 'retry',
      error: `HTTP 429 rate limited: ${rawBody.slice(0, 200)}`,
      delayMs: getRetryAfterMs(response.headers()),
    };
  }
  if (status >= 500) {
    return {
      status: 'retry',
      error: `HTTP ${status}: ${rawBody.slice(0, 200)}`,
      delayMs: 3000,
    };
  }
  return {
    status: 'fatal',
    error: `POST ${path} failed: HTTP ${status} ${rawBody.slice(0, 300)}`,
  };
}

export async function apiPostWithRetry(
  request: APIRequestContext,
  path: string,
  data: unknown,
  maxAttempts = 5
): Promise<Record<string, unknown>> {
  let lastError = 'unknown error';
  for (let attempt = 1; attempt <= maxAttempts; attempt += 1) {
    const response = await request.post(path, {
      data,
      headers: captchaBypassHeaders(),
      failOnStatusCode: false,
    });
    const status = response.status();
    const rawBody = await response.text().catch(() => '');
    const result = classifyApiResponse(status, rawBody, response, path);
    if (result.status === 'success') return result.data;
    lastError = result.error;
    if (result.status === 'fatal') throw new Error(result.error);
    if (result.delayMs && attempt < maxAttempts) {
      await sleep(result.delayMs);
    }
  }
  throw new Error(`POST ${path} failed after ${maxAttempts} attempts: ${lastError}`);
}

export function runPsql(
  sql: string,
  variables: Record<string, string> = {}
): string {
  const namespace =
    process.env.E2E_NAMESPACE || 'fitness-platform-production';
  const pod = process.env.E2E_POSTGRES_POD || 'postgres-0';
  const pguser = process.env.PGUSER || 'fitness_admin';
  const pgpassword = process.env.PGPASSWORD || 'fitpulse';
  const pgdatabase = process.env.PGDATABASE || 'fitness';
  const pghost = process.env.PGHOST || 'localhost';
  const args = [
    'exec',
    '-i',
    '-n',
    namespace,
    pod,
    '--',
    'env',
    `PGPASSWORD=${pgpassword}`,
    `PGUSER=${pguser}`,
    `PGDATABASE=${pgdatabase}`,
    `PGHOST=${pghost}`,
    'psql',
    '-U',
    pguser,
    '-h',
    pghost,
    '-d',
    pgdatabase,
    '-v',
    'ON_ERROR_STOP=1',
    '-qAt',
  ];
  for (const [key, value] of Object.entries(variables)) {
    args.push('-v', `${key}=${value}`);
  }
  const result = spawnSync('kubectl', args, {
    input: sql,
    encoding: 'utf8',
    timeout: 30_000,
    env: { ...process.env, PATH: '/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin' },
  });
  if (result.error) {
    throw new Error(`kubectl exec psql failed to start: ${result.error.message}`);
  }
  if (result.status !== 0) {
    throw new Error(
      `kubectl exec psql failed (exit ${result.status}): ${(result.stderr || result.stdout || '').trim().slice(0, 500)}`
    );
  }
  return (result.stdout || '').trim();
}

export function confirmEmailInDb(email: string): void {
  const output = runPsql(
    `UPDATE users
SET email_confirmed = TRUE, updated_at = NOW()
WHERE email_hash = encode(digest(lower(btrim(:'email')), 'sha256'), 'hex')
RETURNING 1;`,
    { email }
  );
  if (!output.split(/\r?\n/).some((line) => line.trim() === '1')) {
    throw new Error(
      `confirmEmailInDb: user ${email} was not found in the database (output=${JSON.stringify(output)})`
    );
  }
}

export function seedLeaderboardInDb(user: TestUser): void {
  const output = runPsql(
    `INSERT INTO leaderboard (user_id, display_name, points, xp, workouts)
SELECT id, :'display_name', 0, 0, 0
FROM users
WHERE email_hash = encode(digest(lower(btrim(:'email')), 'sha256'), 'hex')
ON CONFLICT (user_id) DO UPDATE SET
  display_name = EXCLUDED.display_name,
  updated_at = CURRENT_TIMESTAMP
RETURNING 1;`,
    { email: user.email, display_name: user.displayName }
  );
  if (!output.split(/\r?\n/).some((line) => line.trim() === '1')) {
    throw new Error(
      `seedLeaderboardInDb: user ${user.email} was not found in the database`
    );
  }
}

export function userExistsInDb(email: string): boolean {
  const output = runPsql(
    `SELECT COUNT(*) FROM users
WHERE email_hash = encode(digest(lower(btrim(:'email')), 'sha256'), 'hex');`,
    { email }
  );
  return Number(output.trim()) > 0;
}

export function deleteTestUserByEmail(email: string): void {
  runPsql(
    `DELETE FROM users
WHERE email_hash = encode(digest(lower(btrim(:'email')), 'sha256'), 'hex');`,
    { email }
  );
}

export function cleanupTestUsers(emails: string[]): void {
  for (const email of emails) {
    try {
      deleteTestUserByEmail(email);
    } catch (error) {
      console.warn(
        `[playwright] Failed to clean up test user ${email}: ${
          error instanceof Error ? error.message : String(error)
        }`
      );
    }
  }
}

export async function registerTestUser(
  request: APIRequestContext,
  prefix: string
): Promise<TestUser> {
  const user = makeTestUser(prefix);
  const body = await apiPostWithRetry(request, '/api/v1/register', {
    email: user.email,
    password: user.password,
    full_name: user.fullName,
    role: 'client',
  });
  if (body.status !== 'ok') {
    throw new Error(
      `Registration for ${user.email} failed: ${JSON.stringify(body).slice(0, 300)}`
    );
  }
  return user;
}

export async function registerConfirmedUser(
  request: APIRequestContext,
  prefix: string,
  options: { leaderboard?: boolean } = {}
): Promise<TestUser> {
  const user = await registerTestUser(request, prefix);
  confirmEmailInDb(user.email);
  if (options.leaderboard) {
    seedLeaderboardInDb(user);
  }
  return user;
}

async function classifyLoginResponse(
  response: Response | null,
  email: string
): Promise<LoginAttemptResult | null> {
  if (!response) return null;
  const status = response.status();
  if (status === 429) {
    const body = await response.text().catch(() => '');
    if (isCaptchaRequiredResponse(response, body)) {
      return {
        status: 'fatal',
        error: `login failed for ${email}: CAPTCHA/rate-limit bypass rejected (HTTP 429, CAPTCHA_BYPASS_TOKEN ${captchaBypassConfiguredLabel()}) ${body.slice(0, 200)}`,
      };
    }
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
  maxAttempts = 5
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
