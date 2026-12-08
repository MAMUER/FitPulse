import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { useApp } from '../contexts/AppContext';
import Ai from './AI';

const refControl = vi.hoisted(() => ({ forceNullMessagesRef: false }));

vi.mock('react', async (importOriginal) => {
  const actual = await importOriginal();
  return {
    ...actual,
    useRef: (init) => {
      if (refControl.forceNullMessagesRef && init === null) {
        return {
          get current() {
            return null;
          },
          set current(_v) {},
        };
      }
      return actual.useRef(init);
    },
  };
});

vi.mock('../contexts/AppContext', () => ({
  useApp: vi.fn(),
}));

describe('AI', () => {
  it('sends message and shows results', () => {
    const sendAI = vi.fn();
    const go = vi.fn();
    useApp.mockReturnValue({
      state: {
        messages: [
          {
            id: 1,
            type: 'user',
            text: 'hi',
            classification: { a: 1 },
            plan: { b: 2 },
            diet: { c: 3 },
          },
          { id: 2, type: 'bot', text: 'ok' },
        ],
        aiClassification: { x: 1 },
        aiPlan: { y: 2 },
        aiDiet: { z: 3 },
      },
      t: (ru, _en) => ru,
      sendAI,
      go,
    });

    render(<Ai />);
    const input = screen.getByPlaceholderText('Например: у меня мало времени');
    fireEvent.change(input, { target: { value: 'test' } });
    fireEvent.keyDown(input, { key: 'Enter' });
    expect(sendAI).toHaveBeenCalled();
    fireEvent.change(input, { target: { value: '' } });
    fireEvent.click(screen.getByRole('button', { name: 'Отправить' }));
    expect(screen.getByText('hi')).toBeInTheDocument();
    expect(screen.getByText('ok')).toBeInTheDocument();
  });

  it('renders ai summary with missing plan and diet', async () => {
    const sendAI = vi.fn();
    const go = vi.fn();
    useApp.mockReturnValue({
      state: {
        messages: [],
        aiClassification: { x: 1 },
        aiPlan: null,
        aiDiet: null,
      },
      t: (ru, _en) => ru,
      sendAI,
      go,
    });
    render(<Ai />);
    await screen.findByText('Классификация');
    expect(screen.getByText('Классификация')).toBeInTheDocument();
  });

  it('renders with empty messages', async () => {
    const sendAI = vi.fn();
    const go = vi.fn();
    useApp.mockReturnValue({
      state: { messages: [] },
      t: (ru, _en) => ru,
      sendAI,
      go,
    });
    render(<Ai />);
    await new Promise((r) => setTimeout(r, 50));
    expect(screen.getByText('FitPulse AI')).toBeInTheDocument();
  });

  it('renders without messages', () => {
    const sendAI = vi.fn();
    const go = vi.fn();
    useApp.mockReturnValue({
      state: { messages: undefined, aiClassification: null },
      t: (ru, _en) => ru,
      sendAI,
      go,
    });
    render(<Ai />);
    expect(screen.getByText('FitPulse AI')).toBeInTheDocument();
  });

  it('sends a quick question as a prompt', () => {
    const quickAI = vi.fn();
    useApp.mockReturnValue({
      state: { messages: [] },
      t: (ru, _en) => ru,
      sendAI: vi.fn(),
      quickAI,
      go: vi.fn(),
    });

    render(<Ai />);
    fireEvent.click(screen.getByRole('button', { name: 'Меню' }));
    expect(quickAI).toHaveBeenCalledWith('Составь меню на сегодня');
  });

  it('shows ai summary when classification present without messages', () => {
    const sendAI = vi.fn();
    const go = vi.fn();
    useApp.mockReturnValue({
      state: {
        messages: [],
        aiClassification: { x: 1 },
        aiPlan: { y: 2 },
        aiDiet: { z: 3 },
      },
      t: (ru, _en) => ru,
      sendAI,
      go,
    });
    render(<Ai />);
    expect(screen.getByText('Классификация')).toBeInTheDocument();
  });

  it('renders messages that have no id', () => {
    useApp.mockReturnValue({
      state: {
        messages: [
          { type: 'user', text: 'без id' },
          { type: 'bot', text: 'ответ' },
        ],
      },
      t: (ru, _en) => ru,
      sendAI: vi.fn(),
      quickAI: vi.fn(),
      go: vi.fn(),
    });

    render(<Ai />);
    expect(screen.getByText('без id')).toBeInTheDocument();
    expect(screen.getByText('ответ')).toBeInTheDocument();
  });

  it('does not send on keys other than Enter', () => {
    const sendAI = vi.fn();
    useApp.mockReturnValue({
      state: { messages: [] },
      t: (ru, _en) => ru,
      sendAI,
      quickAI: vi.fn(),
      go: vi.fn(),
    });

    render(<Ai />);
    fireEvent.keyDown(
      screen.getByPlaceholderText('Например: у меня мало времени'),
      {
        key: 'a',
      }
    );

    expect(sendAI).not.toHaveBeenCalled();
  });

  it('renders diet plan with meals and note', () => {
    useApp.mockReturnValue({
      state: {
        messages: [],
        aiClassification: { x: 1 },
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
            { name: 'Обед' },
          ],
          note: 'Пейте больше воды',
        },
      },
      t: (ru, _en) => ru,
      sendAI: vi.fn(),
      quickAI: vi.fn(),
      go: vi.fn(),
    });

    render(<Ai />);
    expect(screen.getByText('Завтрак')).toBeInTheDocument();
    expect(screen.getByText('Овсянка с ягодами')).toBeInTheDocument();
    expect(screen.getByText('Обед')).toBeInTheDocument();
    expect(screen.getByText('Пейте больше воды')).toBeInTheDocument();
    expect(screen.getByText(/1800/)).toBeInTheDocument();
  });

  it('renders generic key-value data with arrays, objects and null', () => {
    useApp.mockReturnValue({
      state: {
        messages: [],
        aiClassification: { x: 1 },
        aiPlan: { list: [1, 2], nested: { a: 1 }, empty: null },
        aiDiet: null,
      },
      t: (ru, _en) => ru,
      sendAI: vi.fn(),
      quickAI: vi.fn(),
      go: vi.fn(),
    });

    render(<Ai />);
    expect(screen.getByText('list')).toBeInTheDocument();
    expect(screen.getByText('1, 2')).toBeInTheDocument();
    expect(screen.getByText('nested')).toBeInTheDocument();
    expect(screen.getByText('empty')).toBeInTheDocument();
  });

  it('ignores non-object data and uses meal fallbacks', () => {
    useApp.mockReturnValue({
      state: {
        messages: [],
        aiClassification: 'plain-string',
        aiPlan: null,
        aiDiet: { meals: [{}], note: '' },
      },
      t: (ru, _en) => ru,
      sendAI: vi.fn(),
      quickAI: vi.fn(),
      go: vi.fn(),
    });

    render(<Ai />);
    expect(screen.getByText('Классификация')).toBeInTheDocument();
    expect(screen.getByText('Приём пищи')).toBeInTheDocument();
  });

  it('renders diet meta with only goal label and without optional fields', () => {
    useApp.mockReturnValue({
      state: {
        messages: [],
        aiClassification: null,
        aiPlan: null,
        aiDiet: {
          goal_label: 'Поддержание',
          meals: [{ name: 'Ужин' }],
        },
      },
      t: (ru, _en) => ru,
      sendAI: vi.fn(),
      quickAI: vi.fn(),
      go: vi.fn(),
    });

    render(<Ai />);
    expect(screen.getByText(/Поддержание/)).toBeInTheDocument();
    expect(screen.queryByText(/мл/)).not.toBeInTheDocument();
  });

  it('renders diet meta with only total kcal and water fallback', () => {
    useApp.mockReturnValue({
      state: {
        messages: [],
        aiClassification: null,
        aiPlan: null,
        aiDiet: {
          total_kcal: 1500,
          meals: [{ name: 'Перекус' }],
        },
      },
      t: (ru, _en) => ru,
      sendAI: vi.fn(),
      quickAI: vi.fn(),
      go: vi.fn(),
    });

    render(<Ai />);
    expect(screen.getByText(/1500/)).toBeInTheDocument();
    expect(screen.queryByText(/мл/)).not.toBeInTheDocument();
  });

  it('skips auto-scroll when messages ref is unavailable', () => {
    refControl.forceNullMessagesRef = true;
    try {
      useApp.mockReturnValue({
        state: { messages: [{ id: 1, type: 'user', text: 'привет' }] },
        t: (ru, _en) => ru,
        sendAI: vi.fn(),
        quickAI: vi.fn(),
        go: vi.fn(),
      });

      render(<Ai />);
      expect(screen.getByText('привет')).toBeInTheDocument();
    } finally {
      refControl.forceNullMessagesRef = false;
    }
  });
});
