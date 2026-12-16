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
    expect(screen.getByText('1 / 20')).toBeInTheDocument();
    expect(screen.getByLabelText('Арахис')).toBeInTheDocument();
  });

  it('renders section header when section changes', () => {
    const context = setup({
      state: {
        language: 'ru',
        survey: { step: 2 },
      },
    });
    expect(screen.getByText('Цели и активность')).toBeInTheDocument();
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
        survey: { step: 19, programType: 'week' },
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
    expect(screen.getByText('1 / 20')).toBeInTheDocument();
  });

  it('falls back to an empty string for single-choice questions', () => {
    setup({ state: { language: 'ru', survey: { step: 3 } } });

    expect(screen.getByText('4 / 20')).toBeInTheDocument();
  });

  it('renders equipment inventory multi-select', () => {
    const context = setup({
      state: {
        language: 'ru',
        survey: { step: 9 },
      },
    });

    fireEvent.click(screen.getByLabelText('Гантели'));
    fireEvent.click(screen.getByRole('button', { name: 'Далее' }));

    expect(context.surveySelect).toHaveBeenCalledWith(
      'equipmentInventory',
      'Гантели',
      true
    );
  });

  it('renders program type section', () => {
    setup({
      state: {
        language: 'ru',
        survey: { step: 19 },
      },
    });
    expect(screen.getByLabelText('На неделю')).toBeInTheDocument();
    expect(screen.getByLabelText('На месяц')).toBeInTheDocument();
  });
});
