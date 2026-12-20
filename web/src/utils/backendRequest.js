const ALLOWED_PROTOCOLS = new Set(['http:', 'https:']);

function resolveBaseUrl(rawUrl) {
  const trimmed = rawUrl.trim();
  if (!trimmed) {
    return '';
  }
  let parsed;
  try {
    parsed = new URL(trimmed);
  } catch {
    return '';
  }
  if (!ALLOWED_PROTOCOLS.has(parsed.protocol)) {
    return '';
  }
  let pathname = parsed.pathname;
  if (pathname === '/') {
    pathname = '';
  } else {
    while (pathname.endsWith('/')) {
      pathname = pathname.slice(0, -1);
    }
  }
  return `${parsed.origin}${pathname}`;
}

const BACKEND_CONFIG = {
  baseUrl: resolveBaseUrl(import.meta.env.VITE_API_BASE_URL || ''),
  production: import.meta.env.PROD === true,
};

let captchaToken = '';

export function setCaptchaToken(token) {
  captchaToken = typeof token === 'string' ? token : '';
}

function captchaHeaders() {
  return captchaToken ? { 'X-Captcha-Token': captchaToken } : {};
}

const UNSAFE_PATH = /\\|(^|\/)\.\.?($|\/)/;

function hasControlCharacters(value) {
  for (const char of value) {
    const code = char.codePointAt(0);
    if (code < 0x20 || code === 0x7f) return true;
  }
  return false;
}

function buildUrl(path) {
  if (
    typeof path !== 'string' ||
    !path.startsWith('/') ||
    path.startsWith('//') ||
    hasControlCharacters(path) ||
    UNSAFE_PATH.test(path)
  ) {
    throw new Error('Invalid request path');
  }
  return `${BACKEND_CONFIG.baseUrl}${path}`;
}


async function readErrorMessage(res) {
  try {
    const ct = res.headers.get('content-type') || '';
    if (ct.includes('application/json')) {
      const data = await res.json();
      if (typeof data?.message === 'string' && data.message.trim()) return data.message.trim();
      if (typeof data?.error === 'string' && data.error.trim()) return data.error.trim();
      if (typeof data?._raw === 'string' && data._raw.trim()) return data._raw.trim();
      return '';
    }
    const text = (await res.text()).trim();
    return text || '';
  } catch {
    return '';
  }
}

function backendError(status, message = '') {
  const error = new Error(message || `Backend ${status}`);
  error.status = status;
  if (message) error.serverMessage = message;
  return error;
}

let refreshPromise = null;
let sessionInvalid = false;
let sessionExpiredHandler = null;

const NO_REFRESH_PATHS = new Set([
  '/api/v1/login',
  '/api/v1/logout',
  '/api/v1/register',
  '/api/v1/auth/refresh',
  '/api/v1/auth/forgot-password',
  '/api/v1/auth/reset',
  '/api/v1/auth/2fa/verify',
  '/api/v1/auth/confirm',
]);

const SESSION_RESTORE_PATHS = new Set([
  '/api/v1/login',
  '/api/v1/auth/2fa/verify',
  '/api/v1/auth/refresh',
]);

export function setSessionExpiredHandler(handler) {
  sessionExpiredHandler = typeof handler === 'function' ? handler : null;
}

export function resetSessionExpiry() {
  sessionInvalid = false;
}

function expireSession() {
  if (sessionInvalid) return;
  sessionInvalid = true;
  try {
    sessionExpiredHandler?.();
  } catch {
  }
}

async function refreshSession() {
  if (sessionInvalid) return null;
  if (!refreshPromise) {
    refreshPromise = (async () => {
      const res = await fetch(buildUrl('/api/v1/auth/refresh'), {
        method: 'POST',
        credentials: 'include',
        headers: {
          'Content-Type': 'application/json',
          ...captchaHeaders(),
        },
      });
      if (!res.ok) return null;
      if (res.status === 204) return null;
      const data = await res.json();
      sessionInvalid = false;
      return data;
    })().finally(() => {
      refreshPromise = null;
    });
  }
  return refreshPromise;
}

function buildRequestInit(requestOptions) {
  return {
    ...requestOptions,
    credentials: 'include',
    headers: {
      'Content-Type': 'application/json',
      ...captchaHeaders(),
      ...requestOptions.headers,
    },
  };
}

function shouldRefreshResponse({ skipRefresh, refreshOn404, status }) {
  if (skipRefresh || sessionInvalid) return false;
  return status === 401 || (refreshOn404 && status === 404);
}

async function retryAfterRefresh(url, requestOptions, pathname) {
  const refreshed = await refreshSession();
  if (refreshed === null) {
    expireSession();
    return undefined;
  }
  const retry = await fetch(url, buildRequestInit(requestOptions));
  if (retry.ok && SESSION_RESTORE_PATHS.has(pathname)) {
    sessionInvalid = false;
  }
  if (!retry.ok) {
    throw backendError(retry.status, await readErrorMessage(retry));
  }
  return retry.status === 204 ? null : retry.json();
}

async function backendRequest(path, options = {}) {
  const { retryOnNotFound, ...requestOptions } = options;
  const pathname = path.split('?')[0];
  const skipRefresh = NO_REFRESH_PATHS.has(pathname);
  const refreshOn404 = !skipRefresh && (retryOnNotFound ?? path.startsWith('/api/v1/'));
  const url = buildUrl(path);

  const res = await fetch(url, buildRequestInit(requestOptions));
  if (res.ok && SESSION_RESTORE_PATHS.has(pathname)) {
    sessionInvalid = false;
  }

  if (shouldRefreshResponse({ skipRefresh, refreshOn404, status: res.status })) {
    const retried = await retryAfterRefresh(url, requestOptions, pathname);
    if (retried !== undefined) return retried;
  }

  if (!res.ok) {
    throw backendError(res.status, await readErrorMessage(res));
  }
  return res.status === 204 ? null : res.json();
}

export { BACKEND_CONFIG, backendRequest, resolveBaseUrl };
