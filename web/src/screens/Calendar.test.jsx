import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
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
            { title: 'Событие', type: 'unknown', description: '' },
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

  it('deletes event on matching day', async () => {
    const context = makeContext({
      state: {
        showDateModal: true,
        dateModalDate: 1,
        calendarEvents: {
          [getDateKey(YEAR, MONTH, 1)]: [
            { id: 7, title: 'E', type: 'training', time: '09:00' },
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

  it('selects a day and navigates months in the card view', () => {
    const context = makeContext();
    useApp.mockReturnValue(context);

    render(<Calendar />);
    fireEvent.click(screen.getByLabelText('Предыдущий месяц'));
    expect(context.changeCalendar).toHaveBeenLastCalledWith(-1);

    fireEvent.click(screen.getByLabelText('Следующий месяц'));
    expect(context.changeCalendar).toHaveBeenLastCalledWith(1);

    fireEvent.click(document.querySelectorAll('.month button')[0]);
    expect(context.selectCalendarDay).toHaveBeenCalledWith(1);
  });

  it('renders the full calendar page with navigation and day selection', () => {
    const context = makeContext({ state: { calendarOpen: true } });
    useApp.mockReturnValue(context);

    const { container } = render(<Calendar />);
    expect(container.querySelector('.fp-calendar-page')).toBeInTheDocument();

    fireEvent.click(screen.getByRole('button', { name: /Назад/ }));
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
            { id: 1, title: 'Зал', time: '18:00', type: 'gym' },
            { id: 2, title: 'Бассейн', time: '09:00', type: 'pool' },
          ],
        },
      },
    });
    useApp.mockReturnValue(context);

    const { container } = render(<Calendar />);
    const events = container.querySelectorAll('.fp-event');
    expect(events).toHaveLength(2);
    expect(events[0].textContent).toContain('Бассейн');
    expect(events[1].textContent).toContain('Зал');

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
});
