const CONSENT_KEY = 'cookie-consent';

export const CONSENT_ACCEPTED = 'accepted';
export const CONSENT_DECLINED = 'declined';

export function getCookieConsent() {
  try {
    return localStorage.getItem(CONSENT_KEY);
  } catch {
    return null;
  }
}

export function hasConsentDecision() {
  const value = getCookieConsent();
  return value === CONSENT_ACCEPTED || value === CONSENT_DECLINED;
}

export function isCookieConsentAccepted() {
  return getCookieConsent() === CONSENT_ACCEPTED;
}

export function setCookieConsent(value) {
  try {
    localStorage.setItem(CONSENT_KEY, value);
  } catch {
  }
}

function clearCookieString(cookie) {
  const name = cookie.split('=')[0]?.trim();
  if (!name) return;
  const base = name + '=; Max-Age=0; path=/; SameSite=Lax';
  document.cookie = base;
  const host = globalThis.location?.hostname;
  if (!host || host === 'localhost') return;
  document.cookie = base + '; domain=' + host;
  const parts = host.split('.');
  if (parts.length > 2) {
    document.cookie = base + '; domain=.' + parts.slice(-2).join('.');
  }
}

function collectStorageKeys(storage) {
  const keys = new Set(Object.keys(storage));
  for (let i = 0; i < storage.length; i += 1) {
    const key = storage.key(i);
    if (key) keys.add(key);
  }
  return [...keys];
}

function clearStorageByPrefix(storage, prefix) {
  try {
    for (const key of collectStorageKeys(storage)) {
      if (key === CONSENT_KEY) continue;
      if (key.startsWith(prefix)) storage.removeItem(key);
    }
  } catch {
  }
}

function shouldClearCookie(name) {
  if (!name) return false;
  return !name.startsWith('__Host-') && !name.startsWith('__Secure-');
}

function clearJsCookies() {
  try {
    const cookies = document.cookie ? document.cookie.split(';') : [];
    for (const cookie of cookies) {
      const name = cookie.split('=')[0]?.trim();
      if (!shouldClearCookie(name)) continue;
      // Auth cookies are HttpOnly server-side; JS-visible cookies are cleared as non-essential.
      clearCookieString(cookie);
    }
  } catch {
  }
}

export function clearNonEssentialClientStorage() {
  clearStorageByPrefix(localStorage, 'fitpulse-');
  clearStorageByPrefix(sessionStorage, 'fitpulse-');
  clearJsCookies();
}

export function applyCookieConsent(value) {
  if (value === CONSENT_DECLINED) {
    clearNonEssentialClientStorage();
  }
}
