import '@testing-library/jest-dom/vitest';

const localStorageMock = (() => {
  let store = {};
  return {
    getItem: (key) => (Object.hasOwn(store, key) ? store[key] : null),
    setItem: (key, value) => {
      store[key] = String(value);
    },
    removeItem: (key) => {
      delete store[key];
    },
    clear: () => {
      store = {};
    },
    key: (index) => Object.keys(store)[index] ?? null,
    get length() {
      return Object.keys(store).length;
    },
  };
})();

Object.defineProperty(globalThis, 'localStorage', {
  value: localStorageMock,
  writable: true,
  configurable: true,
});

if (!globalThis.crypto) {
  const mockCrypto = {
    getRandomValues: (arr) => {
      for (let i = 0; i < arr.length; i++) {
        arr[i] = Math.floor(Math.random() * 256);
      }
      return arr;
    },
  };
  Object.defineProperty(globalThis, 'crypto', {
    value: mockCrypto,
    writable: true,
    configurable: true,
  });
}

Object.defineProperty(globalThis, 'alert', {
  value: () => {},
  writable: true,
  configurable: true,
});

Object.defineProperty(globalThis, 'confirm', {
  value: () => true,
  writable: true,
  configurable: true,
});

Object.defineProperty(globalThis, 'prompt', {
  value: () => null,
  writable: true,
  configurable: true,
});
