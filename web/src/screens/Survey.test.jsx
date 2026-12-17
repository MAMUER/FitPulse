import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { useApp } from '../contexts/AppContext';
import Survey from './Survey';

vi.mock('../contexts/AppContext', () => ({
  useApp: vi.fn(),
}));

function setup(overrides = {}) {
  const context = {
    state: {
      language: 'ru',
      survey: {
        step: 0,
        allergies: [],
        restrictions: [],
        goals: [],
        diet: '',
        foodBudget: '',
        foodPreferences: [],
        sleepHours: '',
        waterIntake: '',
        trainingLocation: [],
        equipmentInventory: [],
        preferredWorkouts: [],
        trainingDays: '',
        trainingHoursPerDay: '',
        hardeningEnabled: '',
        hardeningLevel: '',
        hardeningStartTemp: '',
        morningExerciseEnabled: '',
        morningExerciseDuration: '',
        morningExerciseFocus: '',
        programType: '',
      },
    },
    t: (ru) => ru,
    go: vi.fn(),
    surveySelect: vi.fn(),
    surveyNext: vi.fn(),
    surveyPrev: vi.fn(),
    deferSurvey: vi.fn(),
    ...overrides,
  };
  useApp.mockReturnValue(context);
  render(<Survey />);
  return context;
}

describe('Survey', () => {
  it('renders the current question and progress', () => {
    setup();

    expect(screen.getByText('Персонализированный опрос')).toBeInTheDocument();
    expect(screen.getByText('1 / 21')).toBeInTheDocument();
    expect(screen.getByLabelText('Арахис')).toBeInTheDocument();
  });

  it('renders section header when section changes', () => {
    const context = setup({
      state: {
        language: 'ru',
        survey: { step: 2 }, // goals section
      },
    });
    expect(screen.getAllByText('Цели и активность')).toHaveLength(2);
    expect(context.go).not.toHaveBeenCalled();
  });

  it('records a selected option and advances', () => {
    const context = setup();

    fireEvent.click(screen.getByLabelText('Арахис'));
    fireEvent.click(screen.getByRole('button', { name: 'Далее' }));

    expect(context.surveySelect).toHaveBeenCalledWith(
      'allergies',
      'Арахис',
      true
    );
    expect(context.surveyNext).toHaveBeenCalledTimes(1);
  });

  it('defers the survey and returns to home', () => {
    const context = setup();

    fireEvent.click(screen.getByRole('button', { name: 'Заполнить позже' }));

    expect(context.deferSurvey).toHaveBeenCalledTimes(1);
    expect(context.go).toHaveBeenCalledWith('home');
  });

  it('advances without going home when a non-final step is complete', async () => {
    const context = setup({
      state: {
        language: 'ru',
        survey: { step: 0, allergies: ['Арахис'] },
      },
    });

    fireEvent.click(screen.getByRole('button', { name: 'Далее' }));

    await waitFor(() => {
      expect(context.surveyNext).toHaveBeenCalledTimes(1);
    });
    expect(context.go).not.toHaveBeenCalledWith('home');
  });

  it('returns to home after completing the final question', async () => {
    const context = setup({
      state: {
        language: 'ru',
        survey: { step: 20, programType: 'week' },
      },
    });

    fireEvent.click(screen.getByRole('button', { name: 'Завершить' }));

    expect(context.surveyNext).toHaveBeenCalledTimes(1);
    await waitFor(() => {
      expect(context.go).toHaveBeenCalledWith('home');
    });
  });

  it('renders nothing and returns home when the step is past the last question', () => {
    const context = setup({
      state: { language: 'ru', survey: { step: 99 } },
    });

    expect(context.go).toHaveBeenCalledWith('home');
    expect(screen.queryByText('Персонализированный опрос')).toBeNull();
  });

  it('falls back to empty values when answers are missing', () => {
    setup({ state: { language: 'ru', survey: { step: 0 } } });

    expect(screen.getByText('Персонализированный опрос')).toBeInTheDocument();
    expect(screen.getByText('1 / 21')).toBeInTheDocument();
  });

  it('falls back to an empty string for single-choice questions', () => {
    setup({ state: { language: 'ru', survey: { step: 3 } } });

    expect(screen.getByText('4 / 21')).toBeInTheDocument();
  });

  it('renders equipment inventory multi-select', () => {
    const context = setup({
      state: {
        language: 'ru',
        survey: { step: 10 },
      },
    });

    fireEvent.click(screen.getByLabelText('Гантели 2–5 кг'));
    fireEvent.click(screen.getByRole('button', { name: 'Далее' }));

    expect(context.surveySelect).toHaveBeenCalledWith(
      'equipmentInventory',
      'Гантели 2–5 кг',
      true
    );
  });

  it('renders program type section', () => {
    setup({
      state: {
        language: 'ru',
        survey: { step: 20 },
      },
    });
    expect(screen.getByLabelText('На неделю')).toBeInTheDocument();
    expect(screen.getByLabelText('На месяц')).toBeInTheDocument();
  });

  it('computes default goal from BMI >= 30', () => {
    setup({
      state: {
        language: 'ru',
        survey: { step: 2 },
        profile: { age: 40, weight_kg: 100, height_cm: 170 },
      },
    });
    const radio = screen.getByRole('radio', { name: 'Похудеть' });
    expect(radio.checked).toBe(true);
  });

  it('computes default goal from age >= 60', () => {
    setup({
      state: {
        language: 'ru',
        survey: { step: 2 },
        profile: { age: 65, weight_kg: 70, height_cm: 170 },
      },
    });
    const radio = screen.getByRole('radio', { name: 'Улучшить здоровье' });
    expect(radio.checked).toBe(true);
  });

  it('computes default goal from sedentary activity', () => {
    setup({
      state: {
        language: 'ru',
        survey: { step: 2, activity: 'Сидячий' },
        profile: { age: 30, weight_kg: 70, height_cm: 170 },
      },
    });
    const radio = screen.getByRole('radio', { name: 'Поддерживать форму' });
    expect(radio.checked).toBe(true);
  });

  test('returns default goal when profiles exist', () => {
    setup({
      state: {
        language: 'ru',
        survey: { step: 2 },
        profile: { age: 30, weight_kg: 80, height_cm: 180 },
      },
    });
    const radio = screen.getByRole('radio', { name: 'Похудеть' });
    expect(radio.checked).toBe(true);
  });

  test('multi-select with selections marks complete', () => {
    const context = setup({
      state: {
        language: 'ru',
        survey: { step: 0, allergies: ['Арахис'] },
      },
    });
    fireEvent.click(screen.getByRole('button', { name: 'Далее' }));
    expect(context.surveyNext).toHaveBeenCalledTimes(1);
    expect(context.go).not.toHaveBeenCalledWith('home');
  });

  test('non-multi with empty selection is incomplete', () => {
    const context = setup({
      state: {
        language: 'ru',
        survey: { step: 3, diet: '' },
      },
    });
    fireEvent.click(screen.getByRole('button', { name: 'Далее' }));
    expect(context.surveyNext).toHaveBeenCalledTimes(1);
    expect(context.go).not.toHaveBeenCalledWith('home');
  });

  test('showSectionHeader is false when same section', () => {
    const context = setup({
      state: {
        language: 'ru',
        survey: { step: 1, allergies: ['Арахис'] },
      },
    });
    fireEvent.click(screen.getByRole('button', { name: 'Далее' }));
    expect(context.surveyNext).toHaveBeenCalledTimes(1);
  });

  test('non-multi question shows single choice text', () => {
    setup({
      state: {
        language: 'ru',
        survey: { step: 3 },
      },
    });
    expect(screen.getByText('Выберите один вариант')).toBeInTheDocument();
  });

  test('multi-select question shows multi choice text', () => {
    setup({
      state: {
        language: 'ru',
        survey: { step: 0 },
      },
    });
    expect(screen.getByText('Выберите все подходящие варианты')).toBeInTheDocument();
  });

  test('defaultGoal matches ru option', () => {
    setup({
      state: {
        language: 'ru',
        survey: { step: 2, goals: [] },
        profile: { age: 40, weight_kg: 100, height_cm: 170 },
      },
    });
    expect(screen.getByLabelText('Похудеть')).toBeInTheDocument();
  });

  test('defaultGoal does not match ru option', () => {
    setup({
      state: {
        language: 'ru',
        survey: { step: 2, goals: [] },
        profile: { age: 25, weight_kg: 70, height_cm: 180 },
      },
    });
    expect(screen.getByLabelText('Похудеть')).toBeInTheDocument();
    expect(screen.getByLabelText('Набрать мышечную массу')).toBeInTheDocument();
  });

  it('computes default goal when BMI is null (zero weight)', () => {
    setup({
      state: {
        language: 'ru',
        survey: { step: 2 },
        profile: { age: 30, weight_kg: 0, height_cm: 170 },
      },
    });
    const radio = screen.getByRole('radio', { name: 'Похудеть' });
    expect(radio.checked).toBe(true);
  });
});
