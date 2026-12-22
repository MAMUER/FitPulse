import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { useApp } from '../contexts/AppContext';
import * as api from '../services/api';
import Ai from './AI';

vi.mock('../services/api', () => ({
  createEvent: vi.fn(),
}));

vi.mock('../contexts/AppContext', () => ({
  useApp: vi.fn(),
}));

function makeContext(overrides = {}) {
  const { state: stateOverrides, ...rest } = overrides;
  return {
    state: {
      messages: [],
      aiClassification: null,
      aiPlan: null,
      aiDiet: null,
      ...stateOverrides,
    },
    t: (ru, _en) => ru,
    clearChat: vi.fn(),
    quickAI: vi.fn(),
    ...rest,
  };
}

describe('AI', () => {
  it('renders menu items', () => {
    const context = makeContext();
    useApp.mockReturnValue(context);

    render(<Ai />);

    expect(screen.getByText('Недельная программа')).toBeInTheDocument();
    expect(screen.getByText('Месячная программа')).toBeInTheDocument();
    expect(screen.getByText('Персонализированная диета')).toBeInTheDocument();
  });

  it('calls quickAI when menu item clicked', () => {
    const quickAI = vi.fn();
    useApp.mockReturnValue({
      state: {
        messages: [],
        aiClassification: null,
        aiPlan: null,
        aiDiet: null,
      },
      t: (ru, _en) => ru,
      clearChat: vi.fn(),
      quickAI,
    });

    render(<Ai />);
    fireEvent.click(
      screen.getByRole('button', { name: /Недельная программа/ })
    );
    expect(quickAI).toHaveBeenCalled();
  });

  it('renders classification block', () => {
    const context = makeContext({
      state: {
        messages: [],
        aiClassification: { x: 1 },
        aiPlan: null,
        aiDiet: null,
      },
      t: (ru, _en) => ru,
      clearChat: vi.fn(),
      quickAI: vi.fn(),
    });

    useApp.mockReturnValue(context);

    render(<Ai />);
    expect(screen.getByText('Классификация')).toBeInTheDocument();
  });

  it('renders plan block', () => {
    const context = makeContext({
      state: {
        messages: [],
        aiClassification: null,
        aiPlan: { y: 2 },
        aiDiet: null,
      },
      t: (ru, _en) => ru,
      clearChat: vi.fn(),
      quickAI: vi.fn(),
    });

    useApp.mockReturnValue(context);

    render(<Ai />);
    expect(screen.getByText('План тренировок')).toBeInTheDocument();
  });

  it('renders diet block', () => {
    const context = makeContext({
      state: {
        messages: [],
        aiClassification: null,
        aiPlan: null,
        aiDiet: { z: 3 },
      },
      t: (ru, _en) => ru,
      clearChat: vi.fn(),
      quickAI: vi.fn(),
    });

    useApp.mockReturnValue(context);

    render(<Ai />);
    expect(screen.getByText('План питания')).toBeInTheDocument();
  });

  it('renders diet plan with meals', () => {
    const context = makeContext({
      state: {
        messages: [],
        aiClassification: null,
        aiPlan: null,
        aiDiet: {
          goal_label: 'Снижение веса',
          total_kcal: 1800,
          water_ml: 2000,
          meals: [
            {
              name: 'Завтрак',
              time: '08:00',
              description: 'Овсянка с ягодами',
              kcal: 400,
              protein_g: 20,
              fat_g: 8,
              carbs_g: 60,
            },
          ],
          note: 'Пейте больше воды',
        },
      },
      t: (ru, _en) => ru,
      clearChat: vi.fn(),
      quickAI: vi.fn(),
    });

    useApp.mockReturnValue(context);

    render(<Ai />);
    expect(screen.getByText('Завтрак')).toBeInTheDocument();
    expect(screen.getByText('Овсянка с ягодами')).toBeInTheDocument();
    expect(screen.getByText('Пейте больше воды')).toBeInTheDocument();
  });

  it('clears chat when clear button clicked', () => {
    const clearChat = vi.fn();
    useApp.mockReturnValue({
      state: {
        messages: [{ id: 1, type: 'user', text: 'hi' }],
        aiClassification: null,
        aiPlan: null,
        aiDiet: null,
      },
      t: (ru, _en) => ru,
      clearChat,
      quickAI: vi.fn(),
    });
    render(<Ai />);
    fireEvent.click(screen.getByText('Очистить'));
    expect(clearChat).toHaveBeenCalled();
  });

  it('renders without messages', () => {
    useApp.mockReturnValue({
      state: {
        messages: undefined,
        aiClassification: null,
        aiPlan: null,
        aiDiet: null,
      },
      t: (ru, _en) => ru,
      clearChat: vi.fn(),
      quickAI: vi.fn(),
    });
    render(<Ai />);
    expect(screen.getByText('FitPulse AI')).toBeInTheDocument();
  });

  it('does not render chat input', () => {
    useApp.mockReturnValue({
      state: {
        messages: [],
        aiClassification: null,
        aiPlan: null,
        aiDiet: null,
      },
      t: (ru, _en) => ru,
      clearChat: vi.fn(),
      quickAI: vi.fn(),
    });
    render(<Ai />);
    expect(
      screen.queryByPlaceholderText('Например: у меня мало времени')
    ).not.toBeInTheDocument();
  });

  it('calls quickAI for each menu item', () => {
    const quickAI = vi.fn();
    useApp.mockReturnValue({
      state: {
        messages: [],
        aiClassification: null,
        aiPlan: null,
        aiDiet: null,
      },
      t: (ru, _en) => ru,
      clearChat: vi.fn(),
      quickAI,
    });

    render(<Ai />);
    fireEvent.click(screen.getByText('Недельная программа'));
    expect(quickAI).toHaveBeenCalled();

    fireEvent.click(screen.getByText('Месячная программа'));
    expect(quickAI).toHaveBeenCalledTimes(2);

    fireEvent.click(screen.getByText('Персонализированная диета'));
    expect(quickAI).toHaveBeenCalledTimes(3);
  });

  it('pretty-prints classification values', () => {
    useApp.mockReturnValue(
      makeContext({
        state: {
          messages: [],
          aiClassification: {
            tags: ['a', 'b'],
            meta: { x: 1 },
            empty: null,
            count: 5,
          },
          aiPlan: null,
          aiDiet: null,
        },
      })
    );

    render(<Ai />);
    expect(screen.getByText('a, b')).toBeInTheDocument();
    expect(screen.getByText('{"x":1}')).toBeInTheDocument();
    expect(screen.getByText('—')).toBeInTheDocument();
    expect(screen.getByText('5')).toBeInTheDocument();
  });

  it('renders no data block for a non-object classification', () => {
    useApp.mockReturnValue(
      makeContext({
        state: {
          messages: [],
          aiClassification: 'not-an-object',
          aiPlan: null,
          aiDiet: null,
        },
      })
    );

    render(<Ai />);
    expect(screen.queryByText('not-an-object')).toBeNull();
  });

  it('creates calendar events for non-rest days and notifies', async () => {
    api.createEvent.mockReset();
    api.createEvent.mockResolvedValue({});
    const loadCalendarEvents = vi.fn().mockResolvedValue(undefined);
    const notify = vi.fn();
    const plan = {
      plan_data: {
        weeks: [
          {
            days: [
              {
                training_date: '2026-05-04T10:00:00',
                training_type: 'Силовая',
                total_duration_minutes: 60,
                exercises: [{ name: 'Приседания' }],
              },
              { training_date: '2026-05-05T10:00:00', is_rest_day: true },
              {
                training_date: '2026-05-06T10:00:00',
                total_duration_minutes: 30,
                exercises: [],
              },
            ],
          },
        ],
      },
    };

    useApp.mockReturnValue(
      makeContext({
        state: {
          messages: [],
          aiClassification: null,
          aiPlan: plan,
          aiDiet: null,
        },
        loadCalendarEvents,
        notify,
      })
    );

    render(<Ai />);

    await waitFor(() => expect(api.createEvent).toHaveBeenCalledTimes(2));
    expect(api.createEvent).toHaveBeenCalledWith(
      expect.objectContaining({
        title: 'Силовая',
        date: '2026-05-04',
        type: 'training',
        description: '60 мин · Приседания',
      })
    );
    expect(api.createEvent).toHaveBeenCalledWith(
      expect.objectContaining({
        title: 'Тренировка',
        date: '2026-05-06',
      })
    );
    expect(loadCalendarEvents).toHaveBeenCalled();
    expect(notify).toHaveBeenCalledWith('2 событий добавлено в календарь');
  });

  it('ignores failed event creation and does not notify', async () => {
    api.createEvent.mockReset();
    api.createEvent.mockRejectedValue(new Error('boom'));
    const loadCalendarEvents = vi.fn();
    const notify = vi.fn();
    const plan = {
      plan_data: {
        weeks: [
          {
            days: [
              {
                training_date: '2026-05-04T10:00:00',
                training_type: 'Силовая',
                total_duration_minutes: 60,
                exercises: [],
              },
              { training_date: '2026-05-05T10:00:00', is_rest_day: true },
              {
                training_type: 'Без даты',
                total_duration_minutes: 10,
                exercises: [],
              },
            ],
          },
        ],
      },
    };

    useApp.mockReturnValue(
      makeContext({
        state: {
          messages: [],
          aiClassification: null,
          aiPlan: plan,
          aiDiet: null,
        },
        loadCalendarEvents,
        notify,
      })
    );

    render(<Ai />);

    await waitFor(() => expect(api.createEvent).toHaveBeenCalledTimes(1));
    expect(loadCalendarEvents).not.toHaveBeenCalled();
    expect(notify).not.toHaveBeenCalled();
  });

  it('does not create events without a plan or weeks', async () => {
    api.createEvent.mockReset();
    const loadCalendarEvents = vi.fn();
    const notify = vi.fn();
    const context = (aiPlan) =>
      makeContext({
        state: {
          messages: [],
          aiClassification: null,
          aiPlan,
          aiDiet: null,
        },
        loadCalendarEvents,
        notify,
      });

    useApp.mockReturnValue(context(null));
    const { unmount } = render(<Ai />);
    expect(api.createEvent).not.toHaveBeenCalled();
    unmount();

    useApp.mockReturnValue(context({ plan_data: { weeks: [] } }));
    render(<Ai />);
    expect(api.createEvent).not.toHaveBeenCalled();
    expect(loadCalendarEvents).not.toHaveBeenCalled();
  });

  it('creates a plan once and again when the plan changes', async () => {
    api.createEvent.mockReset();
    api.createEvent.mockResolvedValue({});
    const loadCalendarEvents = vi.fn();
    const notify = vi.fn();
    const plan = (date, title) => ({
      plan_data: {
        weeks: [
          {
            days: [
              {
                training_date: `${date}T10:00:00`,
                training_type: title,
                total_duration_minutes: 30,
                exercises: [],
              },
            ],
          },
        ],
      },
    });
    const plan1 = plan('2026-05-04', 'A');
    const plan2 = plan('2026-05-11', 'B');

    useApp.mockReturnValue(
      makeContext({
        state: {
          messages: [],
          aiClassification: null,
          aiPlan: plan1,
          aiDiet: null,
        },
        loadCalendarEvents,
        notify,
      })
    );
    const { rerender } = render(<Ai />);
    await waitFor(() => expect(api.createEvent).toHaveBeenCalledTimes(1));
    await waitFor(() => expect(loadCalendarEvents).toHaveBeenCalled());

    const load2 = vi.fn();
    const notify2 = vi.fn();
    useApp.mockReturnValue(
      makeContext({
        state: {
          messages: [],
          aiClassification: null,
          aiPlan: plan1,
          aiDiet: null,
        },
        loadCalendarEvents: load2,
        notify: notify2,
      })
    );
    rerender(<Ai />);
    expect(api.createEvent).toHaveBeenCalledTimes(1);
    expect(load2).not.toHaveBeenCalled();

    useApp.mockReturnValue(
      makeContext({
        state: {
          messages: [],
          aiClassification: null,
          aiPlan: plan2,
          aiDiet: null,
        },
        loadCalendarEvents: load2,
        notify: notify2,
      })
    );
    rerender(<Ai />);
    await waitFor(() => expect(api.createEvent).toHaveBeenCalledTimes(2));
  });

  it('renders diet fallbacks for missing goal, meal and macro fields', () => {
    const context = makeContext({
      state: {
        aiDiet: {
          total_kcal: 1800,
          meals: [{ description: 'Simple' }],
        },
      },
    });
    useApp.mockReturnValue(context);

    render(<Ai />);

    expect(screen.getByText('Simple')).toBeInTheDocument();
    expect(document.body.textContent).toContain('1800');
  });

  it('renders diet macro fallbacks without total calories', () => {
    const context = makeContext({
      state: {
        aiDiet: {
          goal_label: 'Cut',
          meals: [
            {
              name: 'Lunch',
              time: '12:00',
              kcal: 500,
              protein_g: 30,
              fat_g: 15,
              carbs_g: 40,
            },
          ],
        },
      },
    });
    useApp.mockReturnValue(context);

    render(<Ai />);

    expect(screen.getByText('Cut')).toBeInTheDocument();
    expect(screen.getByText('Lunch')).toBeInTheDocument();
  });

  it('renders menu hints when translated hint is empty', () => {
    const context = makeContext({
      t: (_ru, en) => (String(en).endsWith('_hint') ? '' : en),
    });
    useApp.mockReturnValue(context);

    const { container } = render(<Ai />);

    const hints = Array.from(container.querySelectorAll('.ai-menu-hint'));
    expect(hints.length).toBeGreaterThan(0);
    expect(hints.every((hint) => hint.textContent === '')).toBe(true);
  });

  it('handles weeks without days and days without exercises or date', async () => {
    api.createEvent.mockReset();
    api.createEvent.mockResolvedValue({});
    const loadCalendarEvents = vi.fn();
    const notify = vi.fn();
    const context = makeContext({
      state: {
        aiPlan: {
          plan_data: {
            weeks: [
              {},
              {
                days: [
                  {},
                  {
                    training_date: '2026-06-01T10:00:00',
                    training_type: 'Cardio',
                    total_duration_minutes: 20,
                  },
                ],
              },
            ],
          },
        },
      },
      loadCalendarEvents,
      notify,
    });
    useApp.mockReturnValue(context);

    render(<Ai />);

    await waitFor(() => expect(api.createEvent).toHaveBeenCalledTimes(1));
    expect(api.createEvent).toHaveBeenCalledWith(
      expect.objectContaining({
        title: 'Cardio',
        date: '2026-06-01',
        type: 'training',
      })
    );
    expect(loadCalendarEvents).toHaveBeenCalled();
    expect(notify).toHaveBeenCalled();
  });
});
