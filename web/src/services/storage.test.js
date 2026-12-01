import { beforeEach, describe, expect, it } from 'vitest';
import { loadState, saveState } from './storage';

const KEY = 'fitpulse-merged-v1';

describe('storage', () => {
  beforeEach(() => {
    localStorage.clear();
  });

  it('returns null when nothing is stored', () => {
    expect(loadState()).toBeNull();
  });

  it('round-trips a storable state', () => {
    const state = { screen: 'home', points: 10, nested: { a: [1, 2, 3] } };
    saveState(state);
    expect(loadState()).toEqual(state);
  });

  it('returns null when the stored value is not valid JSON', () => {
    localStorage.setItem(KEY, '{not json');
    expect(loadState()).toBeNull();
  });

  it('does not persist values that are not storable', () => {
    saveState({ fn: () => {} });
    expect(localStorage.getItem(KEY)).toBeNull();
  });

  it('does not persist strings beyond the length limit', () => {
    saveState({ big: 'x'.repeat(500_001) });
    expect(localStorage.getItem(KEY)).toBeNull();
  });

  it('does not persist objects deeper than the max depth', () => {
    let deep = {};
    let cursor = deep;
    for (let i = 0; i < 10; i += 1) {
      cursor.child = {};
      cursor = cursor.child;
    }
    saveState(deep);
    expect(localStorage.getItem(KEY)).toBeNull();
  });
});