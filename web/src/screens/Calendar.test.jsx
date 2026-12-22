import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { useApp } from '../contexts/AppContext';
import { getDateKey } from '../utils/helpers';
import Calendar from './Calendar';

vi.mock('../contexts/AppContext', () => ({
  useApp: vi.fn(),
}));

const YEAR = 2026;
const MONTH = 4;

function makeContext(overrides = {}) {
  const { state: stateOverrides, ...rest } = overrides;
  return {
    state: {
      language: 'ru',
      calendarYear: YEAR,
      calendarMonthIndex: MONTH,
      calendarEvents: {},
      ...stateOverrides,
    },
    t: (ru, _en) => ru,
    getMonthName: (_monthIndex, _language) => 'Май',
    loadCalendarEvents: vi.fn(),
    changeCalendar: vi.fn(),
    quickAddEvent: vi.fn(),
    openCalendarPage: vi.fn(),
    closeCalendarPage: vi.fn(),
    selectCalendarDay: vi.fn(),
    closeDateModal: vi.fn(),
    addEvent: vi.fn(),
    deleteCalendarEvent: vi.fn().mockResolvedValue({}),
    ...rest,
  };
}

describe('Calendar', () => {
  beforeEach(() => {
    vi.resetAllMocks();
  });

  it('loads events and shows the day grid', () => {
    const context = makeContext();
    useApp.mockReturnValue(context);

    render(<Calendar />);

    expect(context.loadCalendarEvents).toHaveBeenCalled();
    expect(screen.getByText('PLANNER')).toBeInTheDocument();
    const dayButtons = document.querySelectorAll('.month button');
    expect(dayButtons.length).toBeGreaterThanOrEqual(28);
    expect(dayButtons[0].textContent).toContain('1');
  });

  it('shows event dots in the month grid and filters by type', () => {
    const context = makeContext({
      state: {
        calendarEvents: {
          [getDateKey(YEAR, MONTH, 1)]: [
            { id: 1, title: 'Тренировка', type: 'training', time: '09:00' },
            { id: 2, title: 'Питание', type: 'food', time: '12:00' },
          ],
          [getDateKey(YEAR, MONTH, 2)]: [
            {
              id: 3,
              title: 'Закаливание',
              type: 'recovery',
              time: '18:00',
              color: '#123456',
            },
          ],
          [getDateKey(YEAR, MONTH, 3)]: [
            { id: 4, title: 'Другое', type: 'unknown', time: '08:00' },
          ],
        },
      },
    });
    useApp.mockReturnValue(context);

    render(<Calendar />);

    const dayButton = (day) =>
      Array.from(document.querySelectorAll('.month button')).find(
        (button) => button.textContent.trim() === String(day)
      );

    expect(dayButton(1).querySelectorAll('.fp-dot')).toHaveLength(2);
    expect(dayButton(2).querySelector('.fp-dot')).toBeInTheDocument();
    expect(dayButton(3).querySelector('.fp-dot')).toBeInTheDocument();

    fireEvent.click(screen.getByRole('button', { name: 'Тренировки' }));

    expect(dayButton(1).querySelectorAll('.fp-dot')).toHaveLength(1);
    expect(dayButton(2).querySelector('.fp-dot')).toBeNull();
    expect(dayButton(3).querySelector('.fp-dot')).toBeNull();
  });

  it('adds event from the day modal', () => {
    const context = makeContext({
      state: { showDateModal: true, dateModalDate: 1 },
    });
    useApp.mockReturnValue(context);

    render(<Calendar />);
    fireEvent.change(screen.getByLabelText('Название'), {
      target: { value: 'Тест' },
    });
    fireEvent.change(screen.getByLabelText('Тип'), {
      target: { value: 'food' },
    });
    fireEvent.change(screen.getByLabelText('Время'), {
      target: { value: '10:00' },
    });
    fireEvent.click(screen.getByRole('button', { name: /Добавить событие/ }));

    expect(context.addEvent).toHaveBeenCalled();
  });

  it('deletes event', async () => {
    const context = makeContext({
      state: {
        showDateModal: true,
        dateModalDate: 1,
        calendarEvents: {
          [getDateKey(YEAR, MONTH, 1)]: [
            {
              id: 123,
              title: 'Тренировка',
              type: 'training',
              time: '09:00',
              description: 'test',
            },
          ],
        },
      },
    });
    useApp.mockReturnValue(context);

    render(<Calendar />);
    fireEvent.click(screen.getByRole('button', { name: /Удалить/ }));

    await waitFor(() => expect(context.deleteCalendarEvent).toHaveBeenCalled());
  });

  it('renders the day modal with type and time selectors', () => {
    const context = makeContext({
      state: { showDateModal: true, dateModalDate: 1 },
    });
    useApp.mockReturnValue(context);

    render(<Calendar />);

    expect(screen.getByLabelText('Название')).toBeInTheDocument();
    expect(screen.getByLabelText('Тип')).toBeInTheDocument();
    expect(screen.getByLabelText('Время')).toBeInTheDocument();
    expect(screen.getByText('Нет событий на эту дату')).toBeInTheDocument();
  });

  it('renders events with fallback fields and deletes', async () => {
    const context = makeContext({
      state: {
        showDateModal: true,
        dateModalDate: 1,
        calendarEvents: {
          [getDateKey(YEAR, MONTH, 1)]: [
            {
              title: 'Событие',
              type: 'unknown',
              description: '',
            },
          ],
        },
      },
    });
    useApp.mockReturnValue(context);

    render(<Calendar />);
    expect(screen.getByText('Событие')).toBeInTheDocument();
    fireEvent.click(screen.getByRole('button', { name: /Удалить/ }));

    await waitFor(() => expect(context.deleteCalendarEvent).toHaveBeenCalled());
  });

  it('handles null calendarEventsList', () => {
    const context = makeContext({ state: { calendarEvents: undefined } });
    useApp.mockReturnValue(context);

    render(<Calendar />);

    expect(context.loadCalendarEvents).toHaveBeenCalled();
    expect(screen.getByText('PLANNER')).toBeInTheDocument();
  });

  it('renders events with missing id type and description', async () => {
    const context = makeContext({
      state: {
        showDateModal: true,
        dateModalDate: 1,
        calendarEvents: {
          [getDateKey(YEAR, MONTH, 1)]: [
            {
              id: null,
              title: 'Событие',
              type: 'unknown_type',
              time: null,
              description: null,
            },
          ],
        },
      },
    });
    useApp.mockReturnValue(context);

    render(<Calendar />);
    expect(screen.getByText('Событие')).toBeInTheDocument();

    fireEvent.click(screen.getByRole('button', { name: /Удалить/ }));
    await waitFor(() => expect(context.deleteCalendarEvent).toHaveBeenCalled());
  });

  it('selects a day and navigates months in the card view', () => {
    const context = makeContext();
    useApp.mockReturnValue(context);

    render(<Calendar />);
    fireEvent.click(screen.getByRole('button', { name: 'Предыдущий месяц' }));
    expect(context.changeCalendar).toHaveBeenLastCalledWith(-1);

    fireEvent.click(screen.getByRole('button', { name: 'Следующий месяц' }));
    expect(context.changeCalendar).toHaveBeenLastCalledWith(1);

    fireEvent.click(document.querySelectorAll('.month button')[0]);
    expect(context.selectCalendarDay).toHaveBeenCalledWith(1);
  });

  it('renders the full calendar page with navigation and day selection', () => {
    const context = makeContext({ state: { calendarOpen: true } });
    useApp.mockReturnValue(context);

    const { container } = render(<Calendar />);
    expect(container.querySelector('.fp-calendar-page')).toBeInTheDocument();

    fireEvent.click(screen.getByRole('button', { name: '‹ Назад' }));
    expect(context.changeCalendar).toHaveBeenLastCalledWith(-1);

    fireEvent.click(screen.getByRole('button', { name: 'Сегодня' }));
    expect(context.openCalendarPage).toHaveBeenCalledWith(true);

    fireEvent.click(screen.getByRole('button', { name: /Вперёд/ }));
    expect(context.changeCalendar).toHaveBeenLastCalledWith(1);

    fireEvent.click(document.querySelectorAll('button.fp-calendar-date')[0]);
    expect(context.selectCalendarDay).toHaveBeenCalledWith(1);
  });

  it('lists month events sorted by time and deletes one', () => {
    const context = makeContext({
      state: {
        calendarOpen: true,
        calendarEvents: {
          [getDateKey(YEAR, MONTH, 1)]: [
            { id: 1, title: 'Йога', type: 'training', time: '18:00' },
            { id: 2, title: 'Бассейн', type: 'food', time: '09:00' },
          ],
        },
      },
    });
    useApp.mockReturnValue(context);

    const { container } = render(<Calendar />);
    const events = container.querySelectorAll('.fp-event');
    expect(events).toHaveLength(2);
    expect(events[0].textContent).toContain('Бассейн');
    expect(events[1].textContent).toContain('Йога');

    fireEvent.click(events[0].querySelector('button'));
    expect(context.deleteCalendarEvent).toHaveBeenCalledWith(
      getDateKey(YEAR, MONTH, 1),
      1
    );
  });

  it('adds an event for the selected day from the month list', () => {
    const context = makeContext({
      state: { calendarOpen: true, dateModalDate: 3 },
    });
    useApp.mockReturnValue(context);

    render(<Calendar />);
    fireEvent.click(screen.getByText('+ Добавить'));

    expect(context.selectCalendarDay).toHaveBeenCalledWith(3);
  });

  it('uses current date when year/month are missing', () => {
    const context = makeContext({
      state: { calendarYear: undefined, calendarMonthIndex: undefined },
    });
    useApp.mockReturnValue(context);

    render(<Calendar />);

    expect(screen.getByText('PLANNER')).toBeInTheDocument();
  });

  it('ignores non-array event lists and sorts missing times', () => {
    const keyA = getDateKey(YEAR, MONTH, 1);
    const keyB = getDateKey(YEAR, MONTH, 2);
    const context = makeContext({
      state: {
        calendarOpen: false,
        calendarEvents: {
          [keyA]: { bad: true },
          [keyB]: [
            { id: 1, title: 'Без времени 1' },
            { id: 2, title: 'Без времени 2' },
          ],
        },
      },
    });
    useApp.mockReturnValue(context);

    render(<Calendar />);
    expect(screen.getByText('PLANNER')).toBeInTheDocument();
  });

  it('marks today in compact and open calendar views', () => {
    const now = new Date();
    const compactContext = makeContext({
      state: {
        calendarYear: now.getFullYear(),
        calendarMonthIndex: now.getMonth(),
        calendarOpen: false,
      },
    });
    useApp.mockReturnValue(compactContext);
    const { rerender } = render(<Calendar />);

    const activeDay = document.querySelector('.month button.active');
    expect(activeDay).toBeInTheDocument();
    expect(activeDay.textContent).toContain(String(now.getDate()));

    const openContext = makeContext({
      state: {
        calendarYear: now.getFullYear(),
        calendarMonthIndex: now.getMonth(),
        calendarOpen: true,
      },
    });
    useApp.mockReturnValue(openContext);
    rerender(<Calendar />);

    expect(screen.getAllByText('Сегодня').length).toBeGreaterThan(0);
  });

  it('adds event for today when no day is selected', () => {
    const now = new Date();
    const context = makeContext({
      state: {
        calendarOpen: true,
        calendarYear: now.getFullYear(),
        calendarMonthIndex: now.getMonth(),
        dateModalDate: null,
        selectedCalendarDay: null,
      },
    });
    useApp.mockReturnValue(context);

    render(<Calendar />);
    fireEvent.click(screen.getByText('+ Добавить'));

    expect(context.selectCalendarDay).toHaveBeenCalledWith(now.getDate());
  });

  it('renders month view with events on days', () => {
    const context = makeContext({
      state: {
        calendarOpen: true,
        calendarEvents: {
          [getDateKey(YEAR, MONTH, 1)]: [
            { id: 1, title: 'Йога', type: 'training', time: '09:00' },
          ],
          [getDateKey(YEAR, MONTH, 5)]: [
            { id: 2, title: 'Бег', type: 'training', time: '10:00' },
          ],
        },
      },
    });
    useApp.mockReturnValue(context);

    render(<Calendar />);

    expect(screen.getAllByText('Йога')).toHaveLength(1);
    expect(screen.getAllByText('Бег')).toHaveLength(1);
  });

  it('renders month view with different event types', () => {
    const context = makeContext({
      state: {
        calendarOpen: true,
        calendarEvents: {
          [getDateKey(YEAR, MONTH, 1)]: [
            { id: 1, title: 'Йога', type: 'training', time: '09:00' },
            { id: 2, title: 'Обед', type: 'food', time: '13:00' },
            { id: 3, title: 'Закаливание', type: 'recovery', time: '07:00' },
          ],
        },
      },
    });
    useApp.mockReturnValue(context);

    render(<Calendar />);
    expect(screen.getByText('Йога')).toBeInTheDocument();
    expect(screen.getByText('Обед')).toBeInTheDocument();
    expect(screen.getByText('Закаливание')).toBeInTheDocument();
  });

  it('renders month view with different event types', () => {
    const context = makeContext({
      state: {
        calendarOpen: true,
        calendarEvents: {
          [getDateKey(YEAR, MONTH, 1)]: [
            { id: 1, title: 'Йога', type: 'training', time: '09:00' },
            { id: 2, title: 'Обед', type: 'food', time: '13:00' },
            { id: 3, title: 'Закаливание', type: 'recovery', time: '07:00' },
          ],
        },
      },
    });
    useApp.mockReturnValue(context);

    render(<Calendar />);
    expect(screen.getByText('Йога')).toBeInTheDocument();
    expect(screen.getByText('Обед')).toBeInTheDocument();
    expect(screen.getByText('Закаливание')).toBeInTheDocument();
  });

  it('renders empty month view grid when no events', () => {
    const context = makeContext({
      state: {
        calendarOpen: true,
        calendarEvents: {},
      },
    });
    useApp.mockReturnValue(context);

    render(<Calendar />);
    expect(screen.getByText('PLANNER')).toBeInTheDocument();
    const dayButtons = document.querySelectorAll('.fp-calendar-date');
    expect(dayButtons.length).toBeGreaterThan(0);
  });

  it('navigates months in month view', () => {
    const context = makeContext({
      state: {
        calendarOpen: true,
      },
    });
    useApp.mockReturnValue(context);

    render(<Calendar />);
    fireEvent.click(screen.getByRole('button', { name: '‹ Назад' }));
    expect(context.changeCalendar).toHaveBeenCalledWith(-1);

    fireEvent.click(screen.getByRole('button', { name: /Вперёд/ }));
    expect(context.changeCalendar).toHaveBeenCalledWith(1);
  });

  it('renders selected day event details in open calendar', () => {
    const context = makeContext({
      state: {
        calendarOpen: true,
        calendarEvents: {
          [getDateKey(YEAR, MONTH, 3)]: [
            {
              id: 1,
              title: 'Бег',
              type: 'training',
              time: '10:00',
              info: '5 км',
            },
          ],
        },
        selectedCalendarDay: 3,
      },
    });
    useApp.mockReturnValue(context);

    render(<Calendar />);
    expect(screen.getByText('Бег')).toBeInTheDocument();
    expect(screen.getByText(/5 км/)).toBeInTheDocument();
  });

  it('renders empty state when no events on selected day', () => {
    const context = makeContext({
      state: {
        calendarOpen: true,
        calendarEvents: {},
        selectedCalendarDay: 5,
      },
    });
    useApp.mockReturnValue(context);

    render(<Calendar />);
    expect(screen.getByText(/Событий нет\./)).toBeInTheDocument();
  });

  it('renders today marker in month view', () => {
    const now = new Date();
    const context = makeContext({
      state: {
        calendarOpen: false,
        calendarYear: now.getFullYear(),
        calendarMonthIndex: now.getMonth(),
      },
    });
    useApp.mockReturnValue(context);

    render(<Calendar />);
    const activeDay = document.querySelector('.month button.active');
    expect(activeDay).toBeInTheDocument();
    expect(activeDay.textContent).toContain(String(now.getDate()));
  });

  it('renders event with null id, type, time and description', async () => {
    const context = makeContext({
      state: {
        showDateModal: true,
        dateModalDate: 1,
        calendarEvents: {
          [getDateKey(YEAR, MONTH, 1)]: [
            {
              id: null,
              title: 'Событие',
              type: null,
              time: null,
              description: null,
            },
          ],
        },
      },
    });
    useApp.mockReturnValue(context);

    render(<Calendar />);
    expect(screen.getByText('Событие')).toBeInTheDocument();
    fireEvent.click(screen.getByRole('button', { name: /Удалить/ }));
    await waitFor(() => expect(context.deleteCalendarEvent).toHaveBeenCalled());
  });

  it('selects a day and navigates months in the card view', () => {
    const context = makeContext();
    useApp.mockReturnValue(context);

    render(<Calendar />);
    fireEvent.click(screen.getByRole('button', { name: 'Предыдущий месяц' }));
    expect(context.changeCalendar).toHaveBeenCalledWith(-1);

    fireEvent.click(screen.getByRole('button', { name: 'Следующий месяц' }));
    expect(context.changeCalendar).toHaveBeenCalledWith(1);

    fireEvent.click(screen.getByRole('button', { name: 'Следующий месяц' }));
    expect(context.changeCalendar).toHaveBeenCalledWith(1);

    fireEvent.click(screen.getByRole('button', { name: 'Предыдущий месяц' }));
    expect(context.changeCalendar).toHaveBeenCalledWith(-1);

    fireEvent.click(document.querySelectorAll('.month button')[0]);
    expect(context.selectCalendarDay).toHaveBeenCalledWith(1);
  });

  it('uses current date when year/month are missing', () => {
    const context = makeContext({
      state: { calendarYear: undefined, calendarMonthIndex: undefined },
    });
    useApp.mockReturnValue(context);

    render(<Calendar />);
    expect(screen.getByText('PLANNER')).toBeInTheDocument();
  });

  it('ignores non-array event lists and sorts missing times', () => {
    const context = makeContext({
      state: {
        calendarOpen: false,
        calendarEvents: {
          [getDateKey(YEAR, MONTH, 1)]: { bad: true },
          [getDateKey(YEAR, MONTH, 2)]: [
            { id: 1, title: 'Без времени 1' },
            { id: 2, title: 'Без времени 2' },
          ],
        },
      },
    });
    useApp.mockReturnValue(context);

    render(<Calendar />);
    expect(screen.getByText('PLANNER')).toBeInTheDocument();
  });

  it('navigates months in month view', () => {
    const context = makeContext({
      state: {
        calendarOpen: true,
      },
    });
    useApp.mockReturnValue(context);

    render(<Calendar />);
    fireEvent.click(screen.getByRole('button', { name: '‹ Назад' }));
    expect(context.changeCalendar).toHaveBeenCalledWith(-1);

    fireEvent.click(screen.getByRole('button', { name: /Вперёд/ }));
    expect(context.changeCalendar).toHaveBeenCalledWith(1);
  });

  it('renders selected day event details in open calendar', () => {
    const context = makeContext({
      state: {
        calendarOpen: true,
        calendarEvents: {
          [getDateKey(YEAR, MONTH, 3)]: [
            {
              id: 1,
              title: 'Бег',
              type: 'training',
              time: '10:00',
              info: '5 км',
            },
          ],
        },
        selectedCalendarDay: 3,
      },
    });
    useApp.mockReturnValue(context);

    render(<Calendar />);
    expect(screen.getByText('Бег')).toBeInTheDocument();
    expect(screen.getByText(/5 км/)).toBeInTheDocument();
  });

  it('renders empty state when no events on selected day', () => {
    const context = makeContext({
      state: {
        calendarOpen: true,
        calendarEvents: {},
        selectedCalendarDay: 5,
      },
    });
    useApp.mockReturnValue(context);

    render(<Calendar />);
    expect(screen.getByText(/Событий нет\./)).toBeInTheDocument();
  });

  it('renders today marker in month view', () => {
    const now = new Date();
    const context = makeContext({
      state: {
        calendarOpen: false,
        calendarYear: now.getFullYear(),
        calendarMonthIndex: now.getMonth(),
      },
    });
    useApp.mockReturnValue(context);

    render(<Calendar />);
    const activeDay = document.querySelector('.month button.active');
    expect(activeDay).toBeInTheDocument();
    expect(activeDay.textContent).toContain(String(now.getDate()));
  });

  it('handles delete button click on month view event', async () => {
    const context = makeContext({
      state: {
        calendarOpen: true,
        calendarEvents: {
          [getDateKey(YEAR, MONTH, 1)]: [
            { id: 1, title: 'Йога', type: 'training', time: '09:00' },
          ],
        },
      },
    });
    useApp.mockReturnValue(context);

    render(<Calendar />);
    fireEvent.click(screen.getByRole('button', { name: /Удалить/ }));
    await waitFor(() => expect(context.deleteCalendarEvent).toHaveBeenCalled());
    expect(context.deleteCalendarEvent).toHaveBeenCalledWith(
      getDateKey(YEAR, MONTH, 1),
      0
    );
  });

  it('filters selected-day modal events when a type chip is active', () => {
    const context = makeContext({
      state: {
        showDateModal: true,
        dateModalDate: 1,
        calendarEvents: {
          [getDateKey(YEAR, MONTH, 1)]: [
            { id: 1, title: 'Training event', type: 'training', time: '09:00' },
            { id: 2, title: 'Food event', type: 'food', time: '12:00' },
          ],
        },
      },
    });
    useApp.mockReturnValue(context);

    render(<Calendar />);

    const chips = document.querySelectorAll('.chips button');
    fireEvent.click(chips[1]);

    expect(screen.getByText('Training event')).toBeInTheDocument();
    expect(screen.queryByText('Food event')).not.toBeInTheDocument();
  });
});
