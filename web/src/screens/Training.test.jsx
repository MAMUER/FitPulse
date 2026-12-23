import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { useApp } from '../contexts/AppContext';
import Training from './Training';

vi.mock('../contexts/AppContext', () => ({
  useApp: vi.fn(),
}));

const trainingPlans = [
  {
    id: 1,
    title: ['Силовая база', 'Strength base'],
    level: ['Средний уровень', 'Medium level'],
    duration: '42 мин',
    calories: 420,
    time: '18:30',
    offset: 0,
    exercises: [
      ['Приседания', '3×12'],
      ['Жим лёжа', '3×10'],
      ['Тяга', '3×12'],
      ['Планка', '3×45 с'],
      ['Гиперэкстензия', '3×15'],
    ],
  },
  {
    id: 2,
    title: ['Мобильность и восстановление', 'Mobility and recovery'],
    level: ['Лёгкий уровень', 'Light level'],
    duration: '20 мин',
    calories: 160,
    time: '21:30',
    offset: 1,
    exercises: [
      ['Растяжка', '5 мин'],
      ['Мяч', '5 мин'],
      ['Дыхание', '5 мин'],
      ['Поза', '5 мин'],
    ],
  },
  {
    id: 3,
    title: ['Кардио в бассейне', 'Pool cardio'],
    level: ['Средний уровень', 'Medium level'],
    duration: '35 мин',
    calories: 510,
    time: '10:00',
    offset: 3,
    exercises: [
      ['Плавание', '10 мин'],
      ['Аквааэробика', '15 мин'],
      ['Отдых', '10 мин'],
    ],
  },
];

function makeContext(overrides = {}) {
  const { state: stateOverrides, ...rest } = overrides;
  return {
    state: {
      language: 'ru',
      trainingPeriod: 'day',
      trainingData: {
        day: {
          completed: 1,
          goal: 3,
          calories: 620,
          minutes: 55,
          workouts: ['Силовая база', 'Мобильность'],
        },
        week: {
          completed: 2,
          goal: 5,
          calories: 1200,
          minutes: 120,
          workouts: ['Кардио', 'Силовая'],
        },
        month: {
          completed: 8,
          goal: 16,
          calories: 5200,
          minutes: 520,
          workouts: ['Кардио', 'Силовая', 'Плавание'],
        },
      },
      completedWorkouts: [],
      selectedWorkout: null,
      trainingPlans,
      planStatus: null,
      planId: null,
      planNextUpdate: null,
      planCanUpdate: false,
      profile: {
        name: 'Тест',
        age: 30,
        gender: 'male',
        height_cm: 180,
        weight_kg: 75,
      },
      instructions: {
        gym: 'Протирай тренажёры после использования.',
        pool: 'Принимай душ до и после бассейна.',
        hygiene: 'Используй личное полотенце.',
      },
      ...stateOverrides,
    },
    customExercises: [{ name: 'Становая тяга', sets: '3 × 5' }],
    t: (ru, _en) => ru,
    canEdit: true,
    formatRelativeDate: vi.fn((offset) => `date-${offset}`),
    startWorkout: vi.fn(),
    toggleWorkout: vi.fn(),
    setTrainingPeriod: vi.fn(),
    loadTrainingPlans: vi.fn(),
    loadPlanStatus: vi.fn(),
    requestPlanUpdate: vi.fn(),
    generatePlan: vi.fn(),
    addCustomExercise: vi.fn(),
    removeCustomExercise: vi.fn(),
    quickAI: vi.fn(),
    go: vi.fn(),
    notify: vi.fn(),
    ...rest,
  };
}

describe('Training', () => {
  it('renders the training screen and loads plans', () => {
    const context = makeContext();
    useApp.mockReturnValue(context);

    render(<Training />);

    expect(context.loadTrainingPlans).toHaveBeenCalled();
    expect(screen.getByText('План тренировок')).toBeInTheDocument();
    expect(screen.getByText('1/3')).toBeInTheDocument();
    expect(screen.getAllByText('Силовая база').length).toBeGreaterThan(0);
    expect(
      screen.getAllByText('Мобильность и восстановление').length
    ).toBeGreaterThan(0);
    expect(screen.getAllByText('Кардио в бассейне').length).toBeGreaterThan(0);
    expect(screen.getByText('Правила в зале')).toBeInTheDocument();
  });

  it('switches the training period', () => {
    const context = makeContext();
    useApp.mockReturnValue(context);

    render(<Training />);
    fireEvent.click(screen.getByRole('button', { name: 'Неделя' }));

    expect(context.setTrainingPeriod).toHaveBeenCalledWith('week');
  });

  it('toggles workout details', () => {
    const context = makeContext();
    useApp.mockReturnValue(context);

    render(<Training />);
    fireEvent.click(screen.getAllByText('Упражнения')[0]);

    expect(context.toggleWorkout).toHaveBeenCalledWith(1);
  });

  it('starts a workout session and finishes it', () => {
    const context = makeContext();
    useApp.mockReturnValue(context);

    render(<Training />);
    fireEvent.click(screen.getAllByText('Начать')[0]);

    const finish = screen.getByText('Завершить тренировку');
    expect(finish).toBeInTheDocument();
    fireEvent.click(finish);

    expect(context.startWorkout).toHaveBeenCalledWith('Силовая база');
  });

  it('shows completed workouts as disabled', () => {
    const context = makeContext({
      state: { completedWorkouts: ['Силовая база'] },
    });
    useApp.mockReturnValue(context);

    render(<Training />);

    const completed = screen.getByRole('button', { name: 'Выполнено' });
    expect(completed).toBeDisabled();
  });

  it('marks a workout as completed for the selected period', () => {
    const context = makeContext({ state: { trainingPeriod: 'week' } });
    useApp.mockReturnValue(context);

    render(<Training />);

    expect(screen.getByText('2/5')).toBeInTheDocument();
    expect(screen.getByText('Кардио')).toBeInTheDocument();
  });

  it('adds a custom exercise', () => {
    const context = makeContext();
    useApp.mockReturnValue(context);

    render(<Training />);
    fireEvent.change(screen.getByLabelText('Название упражнения'), {
      target: { value: 'Приседания' },
    });
    fireEvent.change(screen.getByLabelText('Подходы × Повторения'), {
      target: { value: '4 × 12' },
    });
    fireEvent.click(screen.getByText('Добавить'));

    expect(context.addCustomExercise).toHaveBeenCalledWith({
      name: 'Приседания',
      sets: '4 × 12',
    });
  });

  it('renders and removes custom exercises', () => {
    const context = makeContext();
    useApp.mockReturnValue(context);

    render(<Training />);

    expect(screen.getByText('Становая тяга')).toBeInTheDocument();
    fireEvent.click(screen.getByLabelText('Удалить упражнение'));

    expect(context.removeCustomExercise).toHaveBeenCalledWith(0);
  });

  it('renders FitPulse plans and generates a new one', () => {
    const context = makeContext();
    useApp.mockReturnValue(context);

    render(<Training />);

    expect(screen.getByText('Планы FitPulse')).toBeInTheDocument();
    expect(screen.getAllByText('Силовая база').length).toBeGreaterThan(1);
    fireEvent.click(screen.getByText('Сгенерировать план'));

    expect(context.generatePlan).toHaveBeenCalledWith({ durationWeeks: 4 });
  });

  it('blocks plan generation until the profile is complete', () => {
    const context = makeContext({ state: { profile: { name: 'Тест' } } });
    useApp.mockReturnValue(context);
    render(<Training />);

    const button = screen.getByRole('button', { name: /Заполните профиль/ });
    expect(button).toBeDisabled();
    fireEvent.click(button);
    expect(context.generatePlan).not.toHaveBeenCalled();
  });

  it('asks AI for a home exercise', () => {
    const context = makeContext();
    useApp.mockReturnValue(context);

    render(<Training />);
    fireEvent.click(screen.getByText('Спросить AI'));

    expect(context.quickAI).toHaveBeenCalledWith(
      'Предложи упражнение для дома'
    );
  });

  it('renders training instructions', () => {
    const context = makeContext();
    useApp.mockReturnValue(context);

    render(<Training />);

    expect(screen.getByText('Правила в бассейне')).toBeInTheDocument();
    expect(screen.getByText('Гигиена')).toBeInTheDocument();
    expect(
      screen.getByText(/Дезинфицируйте инвентарь после использования/)
    ).toBeInTheDocument();
  });

  it('renders GAN plans from plan_data.days', () => {
    const context = makeContext({
      state: {
        trainingPlans: [
          {
            plan_id: 'gan-1',
            training_goal: 'recovery',
            plan_data: {
              days: [
                {
                  title: 'День восстановления',
                  level: 'Лёгкий',
                  duration: '30',
                  calories: 210,
                  time: '09:00',
                  exercises: [
                    ['Растяжка', '10 мин'],
                    ['Планка', '3 × 45 сек'],
                  ],
                },
              ],
            },
          },
        ],
      },
    });
    useApp.mockReturnValue(context);

    render(<Training />);

    expect(screen.getByText('День восстановления')).toBeInTheDocument();
    expect(screen.getByText('Растяжка')).toBeInTheDocument();
    expect(screen.getByText('Планка')).toBeInTheDocument();
  });

  it('renders GAN plans from plan_data.workouts', () => {
    const context = makeContext({
      state: {
        trainingPlans: [
          {
            plan_id: 'gan-2',
            plan_data: {
              workouts: [{ name: 'День ног' }],
            },
          },
        ],
      },
    });
    useApp.mockReturnValue(context);

    render(<Training />);

    expect(screen.getByText('День ног')).toBeInTheDocument();
  });

  it('skips plans whose plan_data has no days or workouts', () => {
    const context = makeContext({
      state: {
        trainingPlans: [{ plan_id: 'gan-3', plan_data: { duration_weeks: 4 } }],
      },
    });
    useApp.mockReturnValue(context);

    render(<Training />);

    expect(screen.queryByText('День восстановления')).not.toBeInTheDocument();
    expect(screen.queryByText('День ног')).not.toBeInTheDocument();
  });

  it('renders without plans', () => {
    const context = makeContext({
      state: { trainingPlans: null },
    });
    useApp.mockReturnValue(context);

    render(<Training />);

    expect(screen.getByText('Планы FitPulse')).toBeInTheDocument();
    expect(screen.getByText('Сгенерировать план')).toBeInTheDocument();
  });

  it('renders open profile button when profile incomplete', () => {
    const context = makeContext({
      state: { profile: { name: 'Тест' } },
    });
    useApp.mockReturnValue(context);

    render(<Training />);

    const button = screen.getByRole('button', { name: /Открыть профиль/ });
    expect(button).toBeInTheDocument();
    fireEvent.click(button);
    expect(context.go).toHaveBeenCalledWith('profile');
  });

  it('uses fallback when trainingPeriod is undefined', () => {
    const context = makeContext({
      state: { trainingPeriod: undefined },
    });
    useApp.mockReturnValue(context);

    render(<Training />);
    expect(screen.getByText('План тренировок')).toBeInTheDocument();
  });

  it('uses default data when trainingData is undefined', () => {
    const context = makeContext({
      state: { trainingData: undefined },
    });
    useApp.mockReturnValue(context);

    render(<Training />);
    expect(screen.getByText('0/0')).toBeInTheDocument();
  });

  it('uses fallback when data fields are missing', () => {
    const context = makeContext({
      state: {
        trainingData: {
          day: {},
        },
      },
    });
    useApp.mockReturnValue(context);

    render(<Training />);
    expect(screen.getByText('0/0')).toBeInTheDocument();
  });

  it('uses fallback when completedWorkouts is undefined', () => {
    const context = makeContext({
      state: { completedWorkouts: undefined },
    });
    useApp.mockReturnValue(context);

    render(<Training />);
    expect(screen.getAllByText('Начать').length).toBeGreaterThan(0);
  });

  it('uses fallback when customExercises is undefined', () => {
    const context = makeContext({
      customExercises: undefined,
    });
    useApp.mockReturnValue(context);

    render(<Training />);
    expect(screen.queryByText('Становая тяга')).not.toBeInTheDocument();
  });

  it('uses fallback when instructions is undefined', () => {
    const context = makeContext({
      state: { instructions: undefined },
    });
    useApp.mockReturnValue(context);

    render(<Training />);
    expect(screen.getByText('Правила в зале')).toBeInTheDocument();
  });

  it('uses plan fallback id when id and plan_id are missing', () => {
    const context = makeContext({
      state: {
        trainingPlans: [
          {
            training_goal: 'recovery',
            plan_data: {
              days: [
                {
                  title: 'День 1',
                  level: 'Лёгкий',
                  duration: '30',
                  calories: 210,
                  time: '09:00',
                  exercises: [['Растяжка', '10 мин']],
                },
              ],
            },
          },
        ],
      },
    });
    useApp.mockReturnValue(context);

    render(<Training />);
    expect(screen.getByText('День 1')).toBeInTheDocument();
  });

  it('uses day name fallback when title and name are missing', () => {
    const context = makeContext({
      state: {
        trainingPlans: [
          {
            id: 10,
            plan_data: {
              days: [
                {
                  level: 'Лёгкий',
                  duration: '30',
                  calories: 210,
                  time: '09:00',
                  exercises: [['Растяжка', '10 мин']],
                },
              ],
            },
          },
        ],
      },
    });
    useApp.mockReturnValue(context);

    render(<Training />);
    expect(screen.getByText('День 1')).toBeInTheDocument();
  });

  it('handles exercise array element with undefined first element', () => {
    const context = makeContext({
      state: {
        trainingPlans: [
          {
            id: 11,
            plan_data: {
              days: [
                {
                  title: 'День с упражнением',
                  level: 'Лёгкий',
                  duration: '30',
                  calories: 210,
                  time: '09:00',
                  exercises: [[undefined, '10 мин']],
                },
              ],
            },
          },
        ],
      },
    });
    useApp.mockReturnValue(context);

    render(<Training />);
    expect(screen.getByText('День с упражнением')).toBeInTheDocument();
  });

  it('does not add custom exercise when addCustomExercise is undefined', () => {
    const context = makeContext({
      addCustomExercise: undefined,
      customExercises: undefined,
    });
    useApp.mockReturnValue(context);

    render(<Training />);
    fireEvent.change(screen.getByLabelText('Название упражнения'), {
      target: { value: 'Приседания' },
    });
    fireEvent.change(screen.getByLabelText('Подходы × Повторения'), {
      target: { value: '4 × 12' },
    });
    fireEvent.click(screen.getByText('Добавить'));
    expect(screen.queryByText('Становая тяга')).not.toBeInTheDocument();
  });

  it('uses workout title fallback when title is not an array', () => {
    const context = makeContext({
      state: {
        trainingPlans: [
          {
            id: 20,
            title: 'Простой план',
            level: 'Средний',
            duration: '30 мин',
            calories: 200,
            time: '10:00',
            offset: 0,
            exercises: [['Бег', '5 мин']],
          },
        ],
      },
    });
    useApp.mockReturnValue(context);

    render(<Training />);
    expect(screen.getByText('Простой план')).toBeInTheDocument();
  });

  it('uses workout level fallback when level is not an array', () => {
    const context = makeContext({
      state: {
        trainingPlans: [
          {
            id: 21,
            title: ['Уровень план', 'Level plan'],
            level: 'Лёгкий',
            duration: '30 мин',
            calories: 200,
            time: '10:00',
            offset: 0,
            exercises: [['Бег', '5 мин']],
          },
        ],
      },
    });
    useApp.mockReturnValue(context);

    render(<Training />);
    expect(screen.getAllByText('Уровень план').length).toBeGreaterThan(0);
  });

  it('handles non-array exercises', () => {
    const context = makeContext({
      state: {
        trainingPlans: [
          {
            id: 22,
            title: ['Строковые упражнения', 'String exercises'],
            level: ['Средний', 'Medium'],
            duration: '30 мин',
            calories: 200,
            time: '10:00',
            offset: 0,
            exercises: 'не массив',
          },
        ],
      },
    });
    useApp.mockReturnValue(context);

    render(<Training />);
    expect(screen.getAllByText('Строковые упражнения').length).toBeGreaterThan(
      0
    );
  });

  it('uses plan title fallback when title[0] is undefined', () => {
    const context = makeContext({
      state: {
        trainingPlans: [
          {
            id: 30,
            title: [undefined, 'Plan'],
            duration_weeks: 4,
          },
        ],
      },
    });
    useApp.mockReturnValue(context);

    render(<Training />);
    expect(screen.getByText('#1')).toBeInTheDocument();
  });

  it('handles exercise element that is not an array', () => {
    const context = makeContext({
      state: {
        trainingPlans: [
          {
            id: 40,
            plan_data: {
              days: [
                {
                  title: 'Упражнение строка',
                  level: 'Средний',
                  duration: '30 мин',
                  calories: 210,
                  time: '09:00',
                  exercises: ['Бег', 'Планка'],
                },
              ],
            },
          },
        ],
      },
    });
    useApp.mockReturnValue(context);

    render(<Training />);
    expect(screen.getAllByText('Упражнение строка').length).toBeGreaterThan(0);
  });

  it('uses workout name fallback when title is falsy and not array', () => {
    const context = makeContext({
      state: {
        trainingPlans: [
          {
            id: 41,
            plan_data: {
              days: [
                {
                  title: null,
                  name: 'Имя плана',
                  level: 'Средний',
                  duration: '30 мин',
                  calories: 210,
                  time: '09:00',
                  exercises: [['Бег', '5 мин']],
                },
              ],
            },
          },
        ],
      },
    });
    useApp.mockReturnValue(context);

    render(<Training />);
    expect(screen.getAllByText('Имя плана').length).toBeGreaterThan(0);
  });

  it('falls back to name and training_goal for plan cards', () => {
    const context = makeContext({
      state: {
        trainingPlans: [
          {
            id: 50,
            title: null,
            level: ['Уровень', 'Level'],
            name: 'Имя через name',
            duration: '30 мин',
            calories: 100,
            time: '10:00',
            exercises: [],
          },
          {
            id: 51,
            title: null,
            level: ['Уровень', 'Level'],
            training_goal: 'Цель через training_goal',
            duration: '30 мин',
            calories: 100,
            time: '10:00',
            exercises: [],
          },
          {
            id: 52,
            title: null,
            level: ['Уровень', 'Level'],
            duration: '30 мин',
            calories: 100,
            time: '10:00',
            exercises: [],
          },
        ],
      },
    });
    useApp.mockReturnValue(context);

    render(<Training />);
    expect(
      screen.getByText('Имя через name', { selector: 'strong' })
    ).toBeInTheDocument();
    expect(
      screen.getByText('Цель через training_goal', { selector: 'strong' })
    ).toBeInTheDocument();
  });

  it('marks the selected workout as open', () => {
    const context = makeContext({ state: { selectedWorkout: 1 } });
    useApp.mockReturnValue(context);

    render(<Training />);
    const openCards = document.querySelectorAll('.workout-card.open');
    expect(openCards).toHaveLength(1);
    expect(openCards[0]).toHaveTextContent('Силовая база');
  });

  it('shows exercise weight when provided', () => {
    const context = makeContext({
      state: {
        trainingPlans: [
          {
            id: 60,
            title: ['С планом весом', 'Plan with weight'],
            level: ['Средний', 'Medium'],
            duration: '30 мин',
            calories: 200,
            time: '10:00',
            offset: 0,
            exercises: [['Бег', '5 мин', '10 кг']],
          },
        ],
      },
    });
    useApp.mockReturnValue(context);

    render(<Training />);
    expect(screen.getByText('10 кг')).toBeInTheDocument();
  });

  it('renders plan with null title and name', () => {
    const context = makeContext({
      state: {
        trainingPlans: [
          {
            id: 42,
            plan_data: {
              days: [
                {
                  title: null,
                  name: null,
                  level: '�।���',
                  duration: '30 ���',
                  calories: 210,
                  time: '09:00',
                  exercises: [['���', '5 ���']],
                },
              ],
              training_goal: '���� �७�஢��',
            },
          },
        ],
      },
    });
    useApp.mockReturnValue(context);

    render(<Training />);
    expect(screen.getByText('День 1')).toBeInTheDocument();
  });

  it('normalizes non-array and nullish plan_data exercises', () => {
    const context = makeContext({
      state: {
        trainingPlans: [
          {
            id: 43,
            plan_data: {
              days: [
                {
                  title: ['Mixed', 'Mixed'],
                  exercises: ['Pushup', [null, null]],
                },
              ],
            },
          },
        ],
      },
    });
    useApp.mockReturnValue(context);

    render(<Training />);
    expect(screen.getByText('Pushup')).toBeInTheDocument();
  });

  it('renders legacy string and array exercise entries', () => {
    const context = makeContext({
      state: {
        trainingPlans: [
          {
            id: 44,
            title: ['Legacy', 'Legacy'],
            level: ['Medium', 'Medium'],
            duration: '20 min',
            calories: 100,
            time: '10:00',
            offset: 0,
            exercises: ['Pushup', ['Squat', '3x5']],
          },
        ],
      },
    });
    useApp.mockReturnValue(context);

    render(<Training />);
    expect(screen.getByText('Pushup')).toBeInTheDocument();
    expect(screen.getByText('3x5')).toBeInTheDocument();
  });
});
