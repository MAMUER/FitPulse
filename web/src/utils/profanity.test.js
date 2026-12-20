import { describe, expect, it } from 'vitest';
import { containsProfanity } from './profanity';

describe('containsProfanity', () => {
  it('detects russian profanity regardless of case and punctuation', () => {
    expect(containsProfanity('Ты, СУКА, не прав')).toBe(true);
    expect(containsProfanity('нахуй!')).toBe(true);
  });

  it('detects english profanity', () => {
    expect(containsProfanity('you are a Shit-head')).toBe(true);
  });

  it('returns false for clean text', () => {
    expect(containsProfanity('Отличная тренировка сегодня')).toBe(false);
    expect(containsProfanity('Отклонённое блюдо')).toBe(false);
    expect(containsProfanity('Хлеб и мебель')).toBe(false);
  });

  it('detects profanity with punctuation or obfuscation', () => {
    expect(containsProfanity('Х*У*Й')).toBe(true);
    expect(containsProfanity('f.u.c.k')).toBe(true);
    expect(containsProfanity('ёбаный')).toBe(true);
    expect(containsProfanity('заебал')).toBe(true);
  });

  it('returns false for empty or nullish input', () => {
    expect(containsProfanity('')).toBe(false);
    expect(containsProfanity(null)).toBe(false);
    expect(containsProfanity(undefined)).toBe(false);
    expect(containsProfanity('!!!')).toBe(false);
  });
});