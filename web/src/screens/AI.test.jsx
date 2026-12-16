import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { useApp } from '../contexts/AppContext';
import Ai from './AI';

vi.mock('../contexts/AppContext', () => ({
  useApp: vi.fn(),
}));

describe('AI', () => {
  it('renders menu grid with 5 items', () => {
    useApp.mockReturnValue({
      state: { messages: [], aiClassification: null, aiPlan: null, aiDiet: null },
      t: (ru, _en) => ru,
      clearChat: vi.fn(),
      quickAI: vi.fn(),
    });

    render(<Ai />);

    expect(screen.getByText('Недельная программа')).toBeInTheDocument();
    expect(screen.getByText('Месячная программа')).toBeInTheDocument();
    expect(screen.getByText('Персонализированная диета')).toBeInTheDocument();
    expect(screen.getByText('Закаливание')).toBeInTheDocument();
    expect(screen.getByText('Утренняя зарядка')).toBeInTheDocument();
  });

  it('calls quickAI when menu item clicked', () => {
    const quickAI = vi.fn();
    useApp.mockReturnValue({
      state: { messages: [], aiClassification: null, aiPlan: null, aiDiet: null },
      t: (ru, _en) => ru,
      clearChat: vi.fn(),
      quickAI,
    });

    render(<Ai />);
    fireEvent.click(screen.getByRole('button', { name: /^Недельная программа/ }));
    expect(quickAI).toHaveBeenCalled();
  });

  it('renders classification block', () => {
    useApp.mockReturnValue({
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
    render(<Ai />);
    expect(screen.getByText('Классификация')).toBeInTheDocument();
  });

  it('renders plan block', () => {
    useApp.mockReturnValue({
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
    render(<Ai />);
    expect(screen.getByText('План тренировок')).toBeInTheDocument();
  });

  it('renders diet block', () => {
    useApp.mockReturnValue({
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
    render(<Ai />);
    expect(screen.getByText('План питания')).toBeInTheDocument();
  });

  it('renders diet plan with meals', () => {
    useApp.mockReturnValue({
      state: {
        messages: [],
        aiClassification: null,
        aiPlan: null,
        aiDiet: {
          goal_label: 'Снижение веса',
          total_kcal: 1800,
          water_ml: 2000,
          meals: [
            { name: 'Завтрак', time: '08:00', description: 'Овсянка с ягодами', kcal: 400, protein_g: 20, fat_g: 8, carbs_g: 60 },
          ],
          note: 'Пейте больше воды',
        },
      },
      t: (ru, _en) => ru,
      clearChat: vi.fn(),
      quickAI: vi.fn(),
    });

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
    fireEvent.click(screen.getByRole('button', { name: 'Очистить' }));
    expect(clearChat).toHaveBeenCalled();
  });

  it('renders without messages', () => {
    useApp.mockReturnValue({
      state: { messages: undefined, aiClassification: null, aiPlan: null, aiDiet: null },
      t: (ru, _en) => ru,
      clearChat: vi.fn(),
      quickAI: vi.fn(),
    });
    render(<Ai />);
    expect(screen.getByText('FitPulse AI')).toBeInTheDocument();
  });

  it('does not render chat input', () => {
    useApp.mockReturnValue({
      state: { messages: [], aiClassification: null, aiPlan: null, aiDiet: null },
      t: (ru, _en) => ru,
      clearChat: vi.fn(),
      quickAI: vi.fn(),
    });
    render(<Ai />);
    expect(screen.queryByPlaceholderText('Например: у меня мало времени')).not.toBeInTheDocument();
  });
});
