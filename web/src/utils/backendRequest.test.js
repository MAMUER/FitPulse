import { afterEach, describe, expect, it, vi } from 'vitest';

const BASE = 'https://api.example.com/';
const BASE_WITH_PATH = 'https://api.example.com/api/';

function jsonResponse(data, status = 200) {
  return {
    status,
    ok: status >= 200 && status < 300,
    json: async () => data,
  };
}

async function setup({ baseUrl = '', production = false } = {}) {
  vi.unstubAllEnvs();

  if (baseUrl) {
    vi.stubEnv('VITE_API_BASE_URL', baseUrl);
  }

  if (production) {
    vi.stubEnv('NODE_ENV', 'production');
  }

  const fetchMock = vi.fn();
  vi.stubGlobal('fetch', fetchMock);
  vi.resetModules();

  const mod = await import('./backendRequest');

  return { mod, fetchMock };
}

afterEach(() => {
  vi.unstubAllGlobals();
  vi.unstubAllEnvs();
});

describe('resolveBaseUrl', () => {
  let resolveBaseUrl;

  beforeEach(async () => {
    ({ resolveBaseUrl } = (await setup()).mod);
  });

  it('returns an empty string for empty and blank values', () => {
    expect(resolveBaseUrl('')).toBe('');
    expect(resolveBaseUrl('   ')).toBe('');
  });

  it('returns an empty string for unparsable values', () => {
    expect(resolveBaseUrl('not a url')).toBe('');
  });

  it('returns an empty string for disallowed protocols', () => {
    expect(resolveBaseUrl('javascript:alert(1)')).toBe('');
    expect(resolveBaseUrl('ftp://files.example.com')).toBe('');
  });

  it('keeps origin and path without trailing slashes', () => {
    expect(resolveBaseUrl('https://api.example.com')).toBe(
      'https://api.example.com'
    );
    expect(resolveBaseUrl('https://api.example.com///')).toBe(
      'https://api.example.com'
    );
    expect(resolveBaseUrl('  https://api.example.com/api/v1/  ')).toBe(
      'https://api.example.com/api/v1'
    );
  });
});

describe('backendRequest', () => {
  it('uses relative URLs when no base URL is configured', async () => {
    const { mod, fetchMock } = await setup();
    expect(mod.BACKEND_CONFIG.baseUrl).toBe('');

    fetchMock.mockResolvedValue(jsonResponse({ name: 'Михаил' }));
    await expect(mod.backendRequest('/api/v1/profile')).resolves.toEqual({
      name: 'Михаил',
    });
    expect(fetchMock).toHaveBeenCalledWith('/api/v1/profile', {
      credentials: 'include',
      headers: { 'Content-Type': 'application/json' },
    });
  });

  it('rejects paths that are not rooted at the API origin', async () => {
    const { mod, fetchMock } = await setup({ baseUrl: BASE });

    await expect(mod.backendRequest('api/v1/profile')).rejects.toThrow(
      'Invalid request path'
    );
    await expect(mod.backendRequest('//evil.example/x')).rejects.toThrow(
      'Invalid request path'
    );
    await expect(mod.backendRequest('/api/../admin')).rejects.toThrow(
      'Invalid request path'
    );
    await expect(mod.backendRequest('/api\\v1')).rejects.toThrow(
      'Invalid request path'
    );
    await expect(mod.backendRequest('/api/\u0001')).rejects.toThrow(
      'Invalid request path'
    );
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it('ignores an invalid configured base URL', async () => {
    const { mod, fetchMock } = await setup({ baseUrl: 'javascript:alert(1)' });
    expect(mod.BACKEND_CONFIG.baseUrl).toBe('');

    fetchMock.mockResolvedValue(jsonResponse({ ok: true }));
    await mod.backendRequest('/api/v1/profile');
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/v1/profile',
      expect.any(Object)
    );
  });

  it('returns parsed json for a successful request', async () => {
    const { mod, fetchMock } = await setup({ baseUrl: BASE });
    fetchMock.mockResolvedValue(jsonResponse({ name: 'Михаил' }));
    await expect(mod.backendRequest('/api/v1/profile')).resolves.toEqual({
      name: 'Михаил',
    });
    expect(fetchMock).toHaveBeenCalledWith(
      'https://api.example.com/api/v1/profile',
      {
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
      }
    );
  });

  it('merges options and custom headers into request init', async () => {
    const { mod, fetchMock } = await setup({ baseUrl: BASE });
    fetchMock.mockResolvedValue(jsonResponse({ ok: true }));
    await mod.backendRequest('/api/v1/profile', {
      method: 'POST',
      body: '{"a":1}',
      headers: { 'X-Test': '1' },
    });
    expect(fetchMock).toHaveBeenCalledWith(
      'https://api.example.com/api/v1/profile',
      {
        method: 'POST',
        body: '{"a":1}',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json', 'X-Test': '1' },
      }
    );
  });

  it('uses origin and path of a prefixed base URL', async () => {
    const { mod, fetchMock } = await setup({ baseUrl: BASE_WITH_PATH });
    fetchMock.mockResolvedValue(jsonResponse({ ok: true }));
    await mod.backendRequest('/api/v1/profile');
    expect(fetchMock).toHaveBeenCalledWith(
      'https://api.example.com/api/api/v1/profile',
      expect.any(Object)
    );
  });

  it('returns null for 204 responses', async () => {
    const { mod, fetchMock } = await setup();
    fetchMock.mockResolvedValue({
      status: 204,
      ok: true,
      json: vi.fn().mockResolvedValue({}),
    });
    await expect(mod.backendRequest('/api/v1/logout')).resolves.toBeNull();
  });

  it('throws for non-ok responses', async () => {
    const { mod, fetchMock } = await setup();
    fetchMock.mockResolvedValue({
      status: 500,
      ok: false,
      json: async () => ({ error: 'boom' }),
    });
    await expect(mod.backendRequest('/api/v1/profile')).rejects.toMatchObject({
      message: 'Backend 500',
      status: 500,
    });
    expect(fetchMock).toHaveBeenCalledTimes(1);
  });

  it('refreshes and retries after a 401', async () => {
    const { mod, fetchMock } = await setup({
      baseUrl: BASE,
    });
    fetchMock.mockResolvedValueOnce(jsonResponse({}, 401));
    fetchMock.mockResolvedValueOnce(jsonResponse({ refreshed: true }));
    fetchMock.mockResolvedValueOnce(jsonResponse({ retried: true }));
    await expect(mod.backendRequest('/api/v1/profile')).resolves.toEqual({
      retried: true,
    });
    expect(fetchMock).toHaveBeenCalledTimes(3);
    expect(fetchMock.mock.calls[1][0]).toBe(
      'https://api.example.com/api/v1/auth/refresh'
    );
    expect(fetchMock.mock.calls[1][1]).toEqual({
      method: 'POST',
      credentials: 'include',
      headers: { 'Content-Type': 'application/json' },
    });
    expect(fetchMock.mock.calls[2][0]).toBe(
      'https://api.example.com/api/v1/profile'
    );
  });

  it('refreshes and retries after a 404 when retryOnNotFound is set', async () => {
    const { mod, fetchMock } = await setup({ baseUrl: BASE });
    fetchMock.mockResolvedValueOnce(jsonResponse({}, 404));
    fetchMock.mockResolvedValueOnce(jsonResponse({ refreshed: true }));
    fetchMock.mockResolvedValueOnce(jsonResponse({ retried: true }));
    await expect(
      mod.backendRequest('/api/v1/chat', { retryOnNotFound: true })
    ).resolves.toEqual({ retried: true });
    expect(fetchMock).toHaveBeenCalledTimes(3);
    expect(fetchMock.mock.calls[1][0]).toBe(
      'https://api.example.com/api/v1/auth/refresh'
    );
    expect(fetchMock.mock.calls[2][1]).not.toHaveProperty('retryOnNotFound');
  });

  it('refreshes the session and retries a 404 on /api/v1 paths', async () => {
    const { mod, fetchMock } = await setup({ baseUrl: BASE });
    fetchMock
      .mockResolvedValueOnce(jsonResponse({}, 404))
      .mockResolvedValueOnce(jsonResponse({ access_token: 'new' }))
      .mockResolvedValueOnce(jsonResponse({ ok: true }));

    await expect(
      mod.backendRequest('/api/v1/calendar/events')
    ).resolves.toEqual({ ok: true });

    expect(fetchMock).toHaveBeenCalledTimes(3);
    expect(fetchMock.mock.calls[1][0]).toContain('/api/v1/auth/refresh');
    expect(fetchMock.mock.calls[2][0]).toContain('/api/v1/calendar/events');
  });

  it('does not retry a 404 outside /api/v1', async () => {
    const { mod, fetchMock } = await setup({ baseUrl: BASE });
    fetchMock.mockResolvedValueOnce(jsonResponse({}, 404));

    await expect(mod.backendRequest('/health')).rejects.toMatchObject({
      message: 'Backend 404',
      status: 404,
    });
    expect(fetchMock).toHaveBeenCalledTimes(1);
  });

  it('does not recursively refresh when the refresh endpoint rejects', async () => {
    const { mod, fetchMock } = await setup();
    fetchMock.mockResolvedValue(jsonResponse({}, 401));
    await expect(mod.backendRequest('/api/v1/profile')).rejects.toMatchObject({
      message: 'Backend 401',
      status: 401,
    });
    expect(fetchMock).toHaveBeenCalledTimes(2);
  });

  it('falls through to error handling when refresh returns null', async () => {
    const { mod, fetchMock } = await setup();
    fetchMock.mockResolvedValueOnce(jsonResponse({}, 401));
    fetchMock.mockResolvedValueOnce({
      status: 204,
      ok: true,
      json: vi.fn().mockResolvedValue({}),
    });
    await expect(mod.backendRequest('/api/v1/profile')).rejects.toThrow(
      'Backend 401'
    );
    expect(fetchMock).toHaveBeenCalledTimes(2);
  });

  it('throws when the retry fails', async () => {
    const { mod, fetchMock } = await setup();
    fetchMock.mockResolvedValueOnce(jsonResponse({}, 401));
    fetchMock.mockResolvedValueOnce(jsonResponse({ refreshed: true }));
    fetchMock.mockResolvedValueOnce(jsonResponse({ error: 'forbidden' }, 403));
    await expect(mod.backendRequest('/api/v1/profile')).rejects.toThrow(
      'Backend 403'
    );
    expect(fetchMock).toHaveBeenCalledTimes(3);
  });

  it('returns null when a retried request responds with 204', async () => {
    const { mod, fetchMock } = await setup();
    fetchMock.mockResolvedValueOnce(jsonResponse({}, 401));
    fetchMock.mockResolvedValueOnce(jsonResponse({ refreshed: true }));
    fetchMock.mockResolvedValueOnce({
      status: 204,
      ok: true,
      json: vi.fn().mockResolvedValue({}),
    });
    await expect(mod.backendRequest('/api/v1/profile')).resolves.toBeNull();
    expect(fetchMock).toHaveBeenCalledTimes(3);
  });

  it('does not refresh on public auth endpoints', async () => {
    const paths = [
      '/api/v1/login',
      '/api/v1/logout',
      '/api/v1/register',
      '/api/v1/auth/refresh',
      '/api/v1/auth/forgot-password',
      '/api/v1/auth/reset',
      '/api/v1/auth/2fa/verify',
      '/api/v1/auth/confirm',
    ];
    for (const path of paths) {
      const { mod, fetchMock } = await setup();
      fetchMock.mockResolvedValueOnce(jsonResponse({}, 401));
      await expect(mod.backendRequest(path)).rejects.toMatchObject({ status: 401 });
      expect(fetchMock).toHaveBeenCalledTimes(1);
    }
  });

  it('does not refresh on public auth endpoint with query string', async () => {
    const { mod, fetchMock } = await setup();
    fetchMock.mockResolvedValueOnce(jsonResponse({}, 404));
    await expect(mod.backendRequest('/api/v1/auth/confirm?token=abc')).rejects.toMatchObject({ status: 404 });
    expect(fetchMock).toHaveBeenCalledTimes(1);
  });

  it('notifies session expiration once and stops further refreshes', async () => {
    const { mod, fetchMock } = await setup();
    const expired = vi.fn();
    mod.setSessionExpiredHandler(expired);

    fetchMock.mockResolvedValue(jsonResponse({}, 404));
    await expect(mod.backendRequest('/api/v1/calendar/events')).rejects.toMatchObject({ status: 404 });
    expect(expired).toHaveBeenCalledTimes(1);
    expect(fetchMock).toHaveBeenCalledTimes(2);

    await expect(mod.backendRequest('/api/v1/friends/requests')).rejects.toMatchObject({ status: 404 });
    expect(expired).toHaveBeenCalledTimes(1);
    expect(fetchMock).toHaveBeenCalledTimes(3);

    mod.resetSessionExpiry();
    await expect(mod.backendRequest('/api/v1/friends/requests')).rejects.toMatchObject({ status: 404 });
    expect(expired).toHaveBeenCalledTimes(2);
  });

  it('shares a single refresh request across concurrent failures', async () => {
    const { mod, fetchMock } = await setup();
    let resolveRefresh;
    const refreshResponse = new Promise((resolve) => {
      resolveRefresh = resolve;
    });
    fetchMock.mockImplementation((url) => {
      if (String(url).endsWith('/api/v1/auth/refresh')) return refreshResponse;
      if (fetchMock.mock.calls.filter((call) => String(call[0]).includes('/api/v1/auth/refresh')).length > 0) {
        return Promise.resolve(jsonResponse({ ok: true }));
      }
      return Promise.resolve(jsonResponse({}, 404));
    });

    const first = mod.backendRequest('/api/v1/profile');
    const second = mod.backendRequest('/api/v1/biometrics');
    await Promise.resolve();
    resolveRefresh(jsonResponse({ ok: true }));
    await expect(Promise.all([first, second])).resolves.toEqual([{ ok: true }, { ok: true }]);
    const refreshCalls = fetchMock.mock.calls.filter((call) =>
      String(call[0]).includes('/api/v1/auth/refresh')
    );
    expect(refreshCalls).toHaveLength(1);
  });

  it('resets session expiration after a successful login', async () => {
    const { mod, fetchMock } = await setup();
    const expired = vi.fn();
    mod.setSessionExpiredHandler(expired);

    fetchMock.mockResolvedValueOnce(jsonResponse({}, 401)); // profile
    fetchMock.mockResolvedValueOnce(jsonResponse({}, 401)); // refresh fails
    await expect(mod.backendRequest('/api/v1/profile')).rejects.toMatchObject({ status: 401 });
    expect(expired).toHaveBeenCalledTimes(1);

    fetchMock.mockResolvedValueOnce(jsonResponse({ status: 'ok' })); // login succeeds
    await expect(mod.backendRequest('/api/v1/login', { method: 'POST' })).resolves.toEqual({ status: 'ok' });

    fetchMock.mockResolvedValueOnce(jsonResponse({}, 404)); // protected request
    fetchMock.mockResolvedValueOnce(jsonResponse({ refreshed: true }));
    fetchMock.mockResolvedValueOnce(jsonResponse({ ok: true }));
    await expect(mod.backendRequest('/api/v1/profile')).resolves.toEqual({ ok: true });
    expect(expired).toHaveBeenCalledTimes(1);
  });

  it('propagates fetch failures', async () => {
    const { mod, fetchMock } = await setup();
    fetchMock.mockRejectedValue(new Error('network down'));
    await expect(mod.backendRequest('/api/v1/profile')).rejects.toThrow(
      'network down'
    );
  });

  it('sends the captcha token as a header when one is set', async () => {
    const { mod, fetchMock } = await setup();
    fetchMock.mockResolvedValue(jsonResponse({ ok: true }));

    mod.setCaptchaToken('captcha-token');
    await mod.backendRequest('/api/v1/login', { method: 'POST', body: '{}' });

    expect(fetchMock).toHaveBeenCalledWith('/api/v1/login', {
      method: 'POST',
      body: '{}',
      credentials: 'include',
      headers: {
        'Content-Type': 'application/json',
        'X-Captcha-Token': 'captcha-token',
      },
    });
  });

  it('omits the captcha header once the token is cleared', async () => {
    const { mod, fetchMock } = await setup();
    fetchMock.mockResolvedValue(jsonResponse({ ok: true }));

    mod.setCaptchaToken('captcha-token');
    mod.setCaptchaToken(null);
    await mod.backendRequest('/api/v1/login');

    expect(fetchMock.mock.calls[0][1].headers).toEqual({
      'Content-Type': 'application/json',
    });
  });
});
