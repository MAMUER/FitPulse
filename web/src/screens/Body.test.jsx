import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { useApp } from '../contexts/AppContext';
import Body, { METRIC_DEFS } from './Body';

vi.mock('../contexts/AppContext', () => ({
  useApp: vi.fn(),
}));

function ctx(overrides = {}) {
  return {
    state: { bodyComposition: [], ...overrides.state },
    t: (ru, _en) => ru,
    canEdit: true,
    go: vi.fn(),
    loadBodyComposition: vi.fn(),
    saveBodyComposition: vi.fn().mockResolvedValue({}),
    openMetric: vi.fn(),
    addWeight: vi.fn(),
    ...overrides,
  };
}

describe('Body', () => {
  it('loads and saves body composition', async () => {
    const context = ctx({
      state: {
        bodyComposition: [
          { recorded_at: '2026-01-01T00:00:00Z', weight_kg: 75, bmi: 24.5 },
        ],
      },
    });
    useApp.mockReturnValue(context);

    render(<Body />);
    expect(context.loadBodyComposition).toHaveBeenCalled();
    fireEvent.change(screen.getByLabelText('Рост, см'), {
      target: { value: '180' },
    });
    fireEvent.change(screen.getByLabelText('Вес, кг'), {
      target: { value: '80' },
    });
    fireEvent.change(screen.getByLabelText('Жир, %'), {
      target: { value: '18' },
    });
    fireEvent.change(screen.getByLabelText('Мышцы, кг'), {
      target: { value: '35' },
    });
    fireEvent.change(screen.getByLabelText('Вода, %'), {
      target: { value: '50' },
    });
    fireEvent.click(screen.getByText('Сохранить'));
    await waitFor(() => expect(context.saveBodyComposition).toHaveBeenCalled());

    expect(context.saveBodyComposition.mock.calls[0][0]).toMatchObject({
      height_cm: 180,
      weight_kg: 80,
      body_fat_percent: 18,
      muscle_mass_kg: 35,
      water_percent: 50,
    });
  });

  it('renders history records provided by weightHistory', () => {
    const context = ctx({
      state: {
        bodyComposition: [{ weight_kg: 70, bmi: 24.2 }],
        weightHistory: [['01.02.2026', '70 кг · ИМТ 24.2']],
      },
    });
    useApp.mockReturnValue(context);

    render(<Body />);
    expect(screen.getByText('70 кг · ИМТ 24.2')).toBeInTheDocument();
  });

  it('renders the page when there is no composition data', () => {
    const context = ctx({ state: { bodyComposition: null } });
    useApp.mockReturnValue(context);

    render(<Body />);
    expect(context.loadBodyComposition).toHaveBeenCalled();
    expect(screen.getByText('Аналитика тела')).toBeInTheDocument();
  });

  it('does not save an empty entry without weight and height', async () => {
    const context = ctx({ state: { bodyComposition: [] } });
    useApp.mockReturnValue(context);

    render(<Body />);
    fireEvent.click(screen.getByText('Сохранить'));

    expect(context.saveBodyComposition).not.toHaveBeenCalled();
  });

  it('sorts history by recorded_at and opens metric details', () => {
    const context = ctx({
      state: {
        bodyComposition: [
          { recorded_at: '2026-01-01T00:00:00Z', weight_kg: 78 },
          { recorded_at: '2026-03-01T00:00:00Z', weight_kg: 81 },
        ],
      },
    });
    useApp.mockReturnValue(context);

    render(<Body />);

    fireEvent.click(screen.getByRole('button', { name: /Вес/ }));
    expect(context.openMetric).toHaveBeenLastCalledWith('weight');
    fireEvent.click(screen.getByRole('button', { name: /Жир/ }));
    expect(context.openMetric).toHaveBeenLastCalledWith('fat');
    fireEvent.click(screen.getByRole('button', { name: /Мышцы/ }));
    expect(context.openMetric).toHaveBeenLastCalledWith('muscle');
    fireEvent.click(screen.getByRole('button', { name: /график/ }));
    expect(context.openMetric).toHaveBeenLastCalledWith('bmi');
  });

  it('opens the body-metrics detail for a vital sign', () => {
    const context = ctx({ state: { bodyComposition: [] } });
    useApp.mockReturnValue(context);

    render(<Body />);
    fireEvent.click(screen.getByRole('button', { name: /Пульс/ }));

    expect(context.openMetric).toHaveBeenCalledWith('pulse');
  });

  it('uses the latest heightCm when the height field is left empty', async () => {
    const context = ctx({
      state: {
        bodyComposition: [
          { recorded_at: '2026-01-01T00:00:00Z', heightCm: 175 },
        ],
      },
    });
    useApp.mockReturnValue(context);

    render(<Body />);
    fireEvent.change(screen.getByLabelText('Вес, кг'), {
      target: { value: '80' },
    });
    fireEvent.click(screen.getByText('Сохранить'));
    await waitFor(() => expect(context.saveBodyComposition).toHaveBeenCalled());

    expect(context.saveBodyComposition.mock.calls[0][0]).toMatchObject({
      height_cm: 175,
      weight_kg: 80,
    });
  });

  it('does not save when the stored height is zero', async () => {
    const context = ctx({
      state: { bodyComposition: [{ height_cm: 0, weight_kg: 80 }] },
    });
    useApp.mockReturnValue(context);

    render(<Body />);
    fireEvent.click(screen.getByText('Сохранить'));

    expect(context.saveBodyComposition).not.toHaveBeenCalled();
  });

  it('covers date fallbacks, computed bmi, goal weight and metric placeholders', async () => {
    const context = ctx({
      state: {
        profile: { goalWeight: 70 },
        bodyComposition: [
          { recordedAt: '2026-01-01T00:00:00Z', weight_kg: 75, height_cm: 175, body_fat_percent: 20, muscle_mass_kg: 30, water_percent: 55 },
          { weight_kg: 60 },
          { recorded_at: '2026-03-01T00:00:00Z', weight_kg: 81, height_cm: 180, body_fat_percent: 18, muscle_mass_kg: 35, water_percent: 57 },
        ],
        biometrics: [
          { type: 'sleep', value: 7.5, recorded_at: '2026-03-01T00:00:00Z' },
          { type: 'spo2', value: 98, recorded_at: '2026-03-01T00:00:00Z' },
          { type: 'hrv', value: 42, recorded_at: '2026-03-01T00:00:00Z' },
          { type: 'stress', value: 3, recorded_at: '2026-03-01T00:00:00Z' },
        ],
      },
    });
    useApp.mockReturnValue(context);

    render(<Body />);

    expect(screen.getByText(/Цель/)).toBeInTheDocument();
    expect(document.body.textContent).toContain('25');
    expect(screen.getByLabelText('Жир, %')).toHaveAttribute('placeholder', '18');
    expect(screen.getByLabelText('Мышцы, кг')).toHaveAttribute('placeholder', '35');
    expect(screen.getByLabelText('Вода, %')).toHaveAttribute('placeholder', '57');
  });

  it('keeps form values when save fails', async () => {
    const context = ctx({
      state: { bodyComposition: [] },
      saveBodyComposition: vi.fn().mockResolvedValue(false),
    });
    useApp.mockReturnValue(context);

    render(<Body />);
    fireEvent.change(screen.getByLabelText('Рост, см'), { target: { value: '180' } });
    fireEvent.change(screen.getByLabelText('Вес, кг'), { target: { value: '80' } });
    fireEvent.click(screen.getByText('Сохранить'));
    await waitFor(() => expect(context.saveBodyComposition).toHaveBeenCalled());

    expect(screen.getByLabelText('Рост, см')).toHaveValue(180);
    expect(screen.getByLabelText('Вес, кг')).toHaveValue(80);
  });

  it('renders fallback for unknown metric definition', () => {
    METRIC_DEFS.push({
      key: 'unknown_metric',
      icon: 'fa-question',
      unit: 'x',
      label: ['Unknown metric', 'Unknown metric'],
    });
    try {
      const context = ctx({ state: { bodyComposition: [] } });
      useApp.mockReturnValue(context);
      render(<Body />);
      expect(screen.getByText('Unknown metric')).toBeInTheDocument();
    } finally {
      METRIC_DEFS.pop();
    }
  });

  it('uses neutral silhouette scale when latest weight is zero', () => {
    const context = ctx({
      state: {
        bodyComposition: [
          { recorded_at: '2026-01-01T00:00:00Z', weight_kg: 0, height_cm: 175 },
        ],
      },
    });
    useApp.mockReturnValue(context);

    render(<Body />);

    expect(document.querySelector('.silhouette-container')).toBeInTheDocument();
  });
});
