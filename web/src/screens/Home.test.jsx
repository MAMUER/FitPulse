import { act, fireEvent, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { BrowserRouter } from 'react-router-dom';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { AppProvider, useApp } from '../contexts/AppContext';
import Home, { METRICS } from './Home';

vi.mock('../contexts/AppContext', async () => {
  const actual = await vi.importActual('../contexts/AppContext');
  return {
    ...actual,
    useApp: vi.fn(),
  };
});

const story = {
  id: 1,
  title: 'Восстановление',
  description: 'План на сегодня',
  image: '/story.jpg',
};

const defaultContext = {
  state: {
    screen: 'home',
    theme: 'dark',
    highContrast: false,
    language: 'ru',
    profile: { name: 'Михаил' },
    profileImage: null,
    waterIntake: 2,
    waterGoal: 8,
    surveyCompleted: true,
    stories: [story],
    storySeen: [],
    selectedStory: null,
    calendarMonthIndex: new Date().getMonth(),
    calendarYear: new Date().getFullYear(),
    calendarEvents: {},
  },
  t: (ru) => ru,
  getMonthName: () => 'Ноябрь',
  go: vi.fn(),
  toggleTheme: vi.fn(),
  drinkWater: vi.fn(),
  openMetric: vi.fn(),
  changeCalendar: vi.fn(),
  openCalendarPage: vi.fn(),
  openStory: vi.fn(),
  showAllStories: vi.fn(),
  closeStory: vi.fn(),
  nextStory: vi.fn(),
  prevStory: vi.fn(),
  loadBiometrics: vi.fn(),
  loadTrainingPlans: vi.fn(),
  loadAchievements: vi.fn(),
  loadProgress: vi.fn(),
  loadFriendRequests: vi.fn(),
  respondFriendRequest: vi.fn(),
};

function renderHome(overrides = {}) {
  useApp.mockReturnValue({
    ...defaultContext,
    ...overrides,
    state: { ...defaultContext.state, ...overrides.state },
  });
  return render(
    <BrowserRouter>
      <AppProvider>
        <Home />
      </AppProvider>
    </BrowserRouter>
  );
}

describe('Home', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('renders the reference home sections and profile entry', () => {
    renderHome();

    expect(screen.getByText('Привет, Михаил')).toBeInTheDocument();
    expect(screen.getByText('Готов к движению')).toBeInTheDocument();
    expect(screen.getByText('Истории')).toBeInTheDocument();
    expect(screen.getByText('Биоритм сегодня')).toBeInTheDocument();
    expect(screen.getByText('Активность сегодня')).toBeInTheDocument();
    expect(screen.getByText('2 / 8 стаканов')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Профиль' })).toBeInTheDocument();
  });

  it('advances the tip every ten seconds', () => {
    vi.useFakeTimers();
    const nextHack = vi.fn();
    renderHome({ nextHack });

    act(() => {
      vi.advanceTimersByTime(10000);
    });

    expect(nextHack).toHaveBeenCalledTimes(1);
    vi.useRealTimers();
  });

  it('routes profile and theme actions from the home header', async () => {
    const user = userEvent.setup();
    renderHome();

    await user.click(screen.getByRole('button', { name: 'Профиль' }));
    await user.click(screen.getByRole('button', { name: 'Сменить тему' }));

    expect(defaultContext.go).toHaveBeenCalledWith('profile');
    expect(defaultContext.toggleTheme).toHaveBeenCalledTimes(1);
  });

  it('routes the workout action to the training screen', () => {
    renderHome();

    fireEvent.click(screen.getByRole('button', { name: /Начать тренировку/ }));

    expect(defaultContext.go).toHaveBeenCalledWith('training');
  });

  it('opens metric details from a biorhythm card', () => {
    renderHome();

    fireEvent.click(screen.getByRole('button', { name: /Пульс/ }));

    expect(defaultContext.openMetric).toHaveBeenCalledWith('pulse');
  });

  it('adds water using the reference glass counter', () => {
    renderHome();

    fireEvent.click(
      screen.getByRole('button', { name: 'Добавить стакан воды' })
    );

    expect(defaultContext.drinkWater).toHaveBeenCalledTimes(1);
  });

  it('changes the mini calendar month and opens the full calendar', () => {
    renderHome();

    fireEvent.click(screen.getByRole('button', { name: 'Следующий месяц' }));
    fireEvent.click(screen.getByRole('button', { name: 'Все дни' }));

    expect(defaultContext.changeCalendar).toHaveBeenCalledWith(1);
    expect(defaultContext.openCalendarPage).toHaveBeenCalledWith(true);
    expect(defaultContext.go).toHaveBeenCalledWith('calendar');
  });

  it('opens story viewer controls for a selected story', async () => {
    const user = userEvent.setup();
    renderHome();

    await user.click(screen.getByRole('button', { name: /Восстановление/ }));

    expect(defaultContext.openStory).toHaveBeenCalledWith(0);
  });

  it('renders the selected story viewer', () => {
    renderHome({ state: { selectedStory: story } });

    expect(
      screen.getByRole('dialog', { name: 'Восстановление' })
    ).toBeVisible();
    expect(
      screen.getByRole('button', { name: 'Закрыть историю' })
    ).toBeInTheDocument();
  });

  it('offers the survey when personalization is incomplete', () => {
    renderHome({ state: { surveyCompleted: false } });

    fireEvent.click(screen.getByRole('button', { name: 'Продолжить опрос' }));

    expect(defaultContext.go).toHaveBeenCalledWith('survey');
  });

  it('switches the active story with arrows and opens the body screen', () => {
    const s1 = { id: 's1', title: 'История 1', description: 'd1', image: '/1.jpg' };
    const s2 = { id: 's2', title: 'История 2', description: 'd2', image: '/2.jpg' };
    renderHome({ state: { stories: [s1, s2], storySeen: [] } });

    expect(document.querySelector('.fp-story-card strong').textContent).toBe('История 1');

    fireEvent.click(screen.getByLabelText('Следующие истории'));
    expect(document.querySelector('.fp-story-card strong').textContent).toBe('История 2');

    fireEvent.click(screen.getByLabelText('Предыдущие истории'));
    expect(document.querySelector('.fp-story-card strong').textContent).toBe('История 1');

    fireEvent.click(screen.getByText('Открыть всё'));
    expect(defaultContext.go).toHaveBeenCalledWith('body');
  });

  it('navigates months and renders the life hack card', () => {
    renderHome({ state: { hackList: [['fa-dumbbell', 'Держи темп']] } });

    fireEvent.click(screen.getByLabelText('Предыдущий месяц'));
    expect(defaultContext.changeCalendar).toHaveBeenCalledWith(-1);

    fireEvent.click(screen.getByLabelText('Следующий месяц'));
    expect(defaultContext.changeCalendar).toHaveBeenLastCalledWith(1);

    expect(screen.getByText('Держи темп')).toBeInTheDocument();
  });

  it('shows the moon icon for the light theme', () => {
    renderHome({ state: { theme: 'light' } });

    const toggle = screen.getByLabelText('Сменить тему');
    expect(toggle.querySelector('.fa-moon')).toBeInTheDocument();
    expect(toggle.querySelector('.fa-sun')).toBeNull();
  });

  it('renders the profile photo when one is set', () => {
    const { container } = renderHome({
      state: { profileImage: 'data:image/png;base64,AAAA' },
    });

    expect(container.querySelector('.photo img')).toHaveAttribute(
      'src',
      'data:image/png;base64,AAAA'
    );
  });

  it('falls back to the title when a story has no id', () => {
    renderHome({
      state: {
        stories: [{ title: 'Без id', description: 'd', image: '/s.jpg' }],
      },
    });

    expect(screen.getByText('Без id')).toBeInTheDocument();
  });

  it('marks stories that were already seen', () => {
    const { container } = renderHome({ state: { storySeen: [true] } });

    expect(container.querySelector('.fp-story-card.seen')).toBeInTheDocument();
  });

  it('falls back to Russian weekdays for an unknown language', () => {
    const { container } = renderHome({ state: { language: 'de' } });

    expect(container.querySelector('.week .day').textContent).toBe('Пн');
  });

  it('marks today and days that have events', () => {
    const now = new Date();
    const key = `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}-${String(now.getDate()).padStart(2, '0')}`;
    const { container } = renderHome({
      state: {
        calendarMonthIndex: now.getMonth(),
        calendarYear: now.getFullYear(),
        calendarEvents: { [key]: [{ title: 'Тренировка' }] },
      },
    });

    expect(container.querySelector('.month button.active')).toBeInTheDocument();
    expect(
      container.querySelector('.month button.has-event')
    ).toBeInTheDocument();
  });

  it('opens the selected story from the story modal', () => {
    const { container } = renderHome({
      state: {
        selectedStory: {
          title: 'История без id',
          description: 'd',
          image: '/s.jpg',
        },
        selectedStoryIndex: 0,
      },
    });

    const modal = container.querySelector(
      '.fp-story-view, .story-view, .modal-box'
    );
    expect(modal).toBeInTheDocument();
  });

  it('shows unread notifications badge, opens modal and closes by button and Escape', () => {
    renderHome({ state: { friendRequests: [{ id: 'r1', name: 'Ann' }] } });
    const bell = screen.getByRole('button', { name: 'Уведомления' });
    expect(bell.className).toContain('has-unread');

    fireEvent.click(bell);
    const dialog = screen.getByRole('dialog', { name: 'Уведомления' });
    expect(dialog).toBeVisible();
    expect(screen.queryByText('Новых уведомлений нет')).toBeNull();

    fireEvent.click(screen.getByRole('button', { name: 'Закрыть' }));
    expect(screen.queryByRole('dialog', { name: 'Уведомления' })).toBeNull();

    fireEvent.click(bell);
    expect(screen.getByRole('dialog', { name: 'Уведомления' })).toBeVisible();
    fireEvent.keyDown(screen.getByRole('dialog', { name: 'Уведомления' }), { key: 'Escape' });
    expect(screen.queryByRole('dialog', { name: 'Уведомления' })).toBeNull();
  });

  it('renders empty notifications state when there are no friend requests', () => {
    renderHome({ state: { friendRequests: [] } });
    const bell = screen.getByRole('button', { name: 'Уведомления' });
    expect(bell.className).not.toContain('has-unread');
    fireEvent.click(bell);
    expect(screen.getByRole('dialog', { name: 'Уведомления' })).toBeVisible();
    expect(screen.getByText('Новых уведомлений нет')).toBeInTheDocument();
  });

  it('scrollStories no-ops when there are no stories', () => {
    renderHome({ state: { stories: [] } });
    fireEvent.click(screen.getByLabelText('Следующие истории'));
    fireEvent.click(screen.getByLabelText('Предыдущие истории'));
    expect(defaultContext.openStory).not.toHaveBeenCalled();
  });

  it('renders training minutes and readiness when values exist', () => {
    renderHome({
      state: {
        trainingMinutes: 45,
        biometrics: [{ type: 'stress', value: 20, recorded_at: '2026-03-01T00:00:00Z' }],
      },
    });
    expect(document.body.textContent).toContain('45');
    expect(screen.getByText('80')).toBeInTheDocument();
  });

  it('uses fallback key for story without id in selected story progress', () => {
    renderHome({
      state: {
        stories: [{ title: 'Без id', description: 'd', image: '/s.jpg' }],
        selectedStory: { title: 'Без id', description: 'd', image: '/s.jpg' },
      },
    });
    expect(screen.getByRole('dialog', { name: 'Без id' })).toBeVisible();
  });

  it('renders fallback for unknown metric key', () => {
    METRICS.push({ key: 'unknown_metric', icon: 'fa-x', value: '0', unit: 'u', label: ['Неизв', 'Unknown'], color: 'var(--red)' });
    try {
      renderHome();
      expect(screen.getByText('Неизв')).toBeInTheDocument();
      expect(screen.getAllByText('—').length).toBeGreaterThan(0);
    } finally {
      METRICS.pop();
    }
  });

  it('opens body from activity details link', () => {
    renderHome();
    fireEvent.click(screen.getByRole('button', { name: 'Подробнее' }));
    expect(defaultContext.go).toHaveBeenCalledWith('body');
  });

  it('renders safe fallbacks when profile/calendar/stories/biometrics are missing', () => {
    renderHome({
      state: {
        profile: {},
        profileImage: null,
        stories: null,
        storySeen: null,
        calendarMonthIndex: undefined,
        calendarYear: undefined,
        calendarEvents: null,
        biometrics: null,
        friendRequests: [],
      },
    });

    expect(screen.getByText('Привет!')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Профиль' })).toHaveTextContent('Я');
  });
});
