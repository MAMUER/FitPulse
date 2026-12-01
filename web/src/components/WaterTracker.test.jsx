import { fireEvent, render, screen } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { useApp } from '../contexts/AppContext';
import WaterTracker from './WaterTracker';

vi.mock('../contexts/AppContext', () => ({
  useApp: vi.fn(),
}));

function setup(state = {}) {
  const drinkWater = vi.fn();
  const removeWater = vi.fn();
  useApp.mockReturnValue({
    state: { waterIntake: 3, waterGoal: 8, ...state },
    t: (ru, _en) => ru,
    drinkWater,
    removeWater,
  });
  return { drinkWater, removeWater };
}

describe('WaterTracker', () => {
  beforeEach(() => {
    vi.resetAllMocks();
  });

  it('renders intake, goal and wires the add/remove buttons', () => {
    const { drinkWater, removeWater } = setup();
    render(<WaterTracker />);
    expect(screen.getByText(/3 \/ 8/)).toBeInTheDocument();

    fireEvent.click(screen.getByRole('button', { name: /Добавить/ }));
    expect(drinkWater).toHaveBeenCalledTimes(1);

    fireEvent.click(screen.getByRole('button', { name: /Убрать/ }));
    expect(removeWater).toHaveBeenCalledTimes(1);
  });

  it('disables the remove button and guards progress when goal is non-positive', () => {
    setup({ waterIntake: 0, waterGoal: -4 });
    const { container } = render(<WaterTracker />);
    const removeBtn = screen.getByRole('button', { name: /Убрать/ });
    expect(removeBtn).toBeDisabled();
    const bar = container.querySelector('.water-progress > div');
    expect(bar).toHaveStyle({ width: '0%' });
  });
});