import { isCookieConsentAccepted } from './consent';

const KEY = 'fitpulse-merged-v1';

try {
  for (let i = localStorage.length - 1; i >= 0; i -= 1) {
    const k = localStorage.key(i);
    if (k?.startsWith('fitpulse-merged-v') && k !== KEY) {
      localStorage.removeItem(k);
    }
  }
} catch {
}
const MAX_DEPTH = 8;
const MAX_STRING_LENGTH = 500_000;

function isStorable(value, depth = 0) {
  if (value === null) return true;
  switch (typeof value) {
    case 'string':
      return value.length <= MAX_STRING_LENGTH;
    case 'number':
      return Number.isFinite(value);
    case 'boolean':
      return true;
    case 'object':
      break;
    default:
      return false;
  }
  if (depth >= MAX_DEPTH) return false;
  const items = Array.isArray(value) ? value : Object.values(value);
  return items.every((item) => isStorable(item, depth + 1));
}

export const loadState = () => {
  try {
    if (!isCookieConsentAccepted()) return null;
    const raw = localStorage.getItem(KEY);
    if (!raw) return null;
    return JSON.parse(raw);
  } catch {
    return null;
  }
};

export const saveState = (state) => {
  try {
    if (!isCookieConsentAccepted()) return;
    if (!isStorable(state)) return;
    localStorage.setItem(KEY, JSON.stringify(state));
  } catch {
  }
};
