import { describe, expect, it } from 'vitest';
import { createBiometrics } from './biometrics';

describe('createBiometrics', () => {
  it('returns null when there are no records', () => {
    const b = createBiometrics([]);
    expect(b.latestOf('heart_rate')).toBeNull();
  });

  it('returns the latest value by timestamp', () => {
    const b = createBiometrics([
      { metric_type: 'heart_rate', value: 60, timestamp: '2026-01-01T00:00:00Z' },
      { metric_type: 'heart_rate', value: 80, timestamp: '2026-01-02T00:00:00Z' },
    ]);
    expect(b.latestOf('heart_rate')).toBe(80);
  });

  it('matches metric types by substring', () => {
    const b = createBiometrics([
      { metric_type: 'resting_heart_rate', value: 55, timestamp: '2026-01-01T00:00:00Z' },
    ]);
    expect(b.latestOf('heart_rate')).toBe(55);
  });

  it('parses string values and ignores invalid ones', () => {
    const b = createBiometrics([
      { metric_type: 'spo2', value: '95.5', timestamp: '2026-01-01T00:00:00Z' },
    ]);
    expect(b.latestOf('spo2')).toBe(95.5);
  });

  it('handles missing timestamps', () => {
    const b = createBiometrics([{ metric_type: 'hrv', value: 42 }]);
    expect(b.latestOf('hrv')).toBe(42);
  });

  it('formats values', () => {
    const b = createBiometrics([]);
    expect(b.fmt(null)).toBe('—');
    expect(b.fmt(Number.NaN)).toBe('—');
    expect(b.fmt(10)).toBe('10');
    expect(b.fmt(10.5, 1)).toBe('10.5');
    expect(b.fmt(10.0, 2)).toBe('10');
  });

  it('supports alternative field names for type, value and time', () => {
    const b = createBiometrics([
      { metricType: 'heart_rate', Value: 70, measured_at: '2026-01-01T00:00:00Z' },
      { type: 'heart_rate', value: 75, date: '2026-01-02T00:00:00Z' },
      { metric_type: 'heart_rate', value: 99, Timestamp: '2026-01-03T00:00:00Z' },
    ]);
    expect(b.latestOf('heart_rate')).toBe(99);
  });

  it('treats records with an invalid timestamp as time zero', () => {
    const b = createBiometrics([
      { metric_type: 'weight', value: 80, timestamp: 'not-a-date' },
    ]);
    expect(b.latestOf('weight')).toBe(80);
  });

  it('ignores records with no recognizable metric type', () => {
    const b = createBiometrics([{ value: 10 }]);
    expect(b.latestOf('heart_rate')).toBeNull();
  });

  it('keeps the latest value when records arrive out of order', () => {
    const b = createBiometrics([
      { metric_type: 'heart_rate', value: 90, timestamp: '2026-01-03T00:00:00Z' },
      { metric_type: 'heart_rate', value: 60, timestamp: '2026-01-01T00:00:00Z' },
      { metric_type: 'heart_rate', value: 75, timestamp: '2026-01-02T00:00:00Z' },
    ]);
    expect(b.latestOf('heart_rate')).toBe(90);
  });
});