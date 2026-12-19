import { beforeEach, describe, expect, it, vi } from 'vitest';

const KEY = 'fitpulse-merged-v1';
const CONSENT_KEY = 'cookie-consent';

async function loadStorage() {
  return import('./storage.js');
}

describe('storage', () => {
  beforeEach(() => {
    localStorage.clear();
    localStorage.setItem(CONSENT_KEY, 'accepted');
    vi.resetModules();
    vi.unstubAllGlobals();
  });

  it('returns null when nothing is stored', async () => {
    const { loadState } = await loadStorage();
    expect(loadState()).toBeNull();
  });

  it('round-trips a storable state', async () => {
    const { loadState, saveState } = await loadStorage();
    const state = { screen: 'home', points: 10, nested: { a: [1, 2, 3] } };
    saveState(state);
    expect(loadState()).toEqual(state);
  });

  it('returns null when the stored value is not valid JSON', async () => {
    localStorage.setItem(KEY, '{not json');
    const { loadState } = await loadStorage();
    expect(loadState()).toBeNull();
  });

  it('does not persist values that are not storable', async () => {
    const { saveState } = await loadStorage();
    saveState({ fn: () => {} });
    expect(localStorage.getItem(KEY)).toBeNull();
  });

  it('does not persist strings beyond the length limit', async () => {
    const { saveState } = await loadStorage();
    saveState({ big: 'x'.repeat(500_001) });
    expect(localStorage.getItem(KEY)).toBeNull();
  });

  it('does not persist objects deeper than the max depth', async () => {
    const { saveState } = await loadStorage();
    let deep = {};
    let cursor = deep;
    for (let i = 0; i < 10; i += 1) {
      cursor.child = {};
      cursor = cursor.child;
    }
    saveState(deep);
    expect(localStorage.getItem(KEY)).toBeNull();
  });

  it('rejects non-storable primitives and accepts booleans/null', async () => {
    const { saveState } = await loadStorage();
    saveState(undefined);
    expect(localStorage.getItem(KEY)).toBeNull();

    saveState(Number.NaN);
    expect(localStorage.getItem(KEY)).toBeNull();

    saveState(true);
    expect(localStorage.getItem(KEY)).toBe('true');

    localStorage.clear();
    localStorage.setItem(CONSENT_KEY, 'accepted');
    saveState(null);
    expect(localStorage.getItem(KEY)).toBe('null');
  });

  it('does not load or save when consent is declined', async () => {
    localStorage.setItem(CONSENT_KEY, 'declined');
    localStorage.setItem(KEY, '{"screen":"home"}');
    const { loadState, saveState } = await loadStorage();
    expect(loadState()).toBeNull();
    saveState({ screen: 'profile' });
    expect(localStorage.getItem(KEY)).toBe('{"screen":"home"}');
  });

  it('removes stale versioned keys on module load', async () => {
    const store = new Map([
      [CONSENT_KEY, 'accepted'],
      ['fitpulse-merged-v0', '{"old":true}'],
      ['fitpulse-merged-v2', '{"old":true}'],
      [KEY, '{"current":true}'],
      ['other-key', '1'],
    ]);
    const localStorageMock = {
      get length() {
        return store.size;
      },
      key(i) {
        return Array.from(store.keys())[i] ?? null;
      },
      getItem(k) {
        return store.has(k) ? store.get(k) : null;
      },
      setItem(k, v) {
        store.set(k, String(v));
      },
      removeItem(k) {
        store.delete(k);
      },
      clear() {
        store.clear();
      },
    };
    vi.stubGlobal('localStorage', localStorageMock);

    await import('./storage.js');

    expect(localStorageMock.getItem('fitpulse-merged-v0')).toBeNull();
    expect(localStorageMock.getItem('fitpulse-merged-v2')).toBeNull();
    expect(localStorageMock.getItem(KEY)).toBe('{"current":true}');
    expect(localStorageMock.getItem('other-key')).toBe('1');
  });
});
