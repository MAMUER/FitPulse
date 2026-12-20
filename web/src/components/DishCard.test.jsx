import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import DishCard from './DishCard';

const t = (ru, _en) => ru;

describe('DishCard', () => {
  it('renders dish info and choose action', () => {
    render(
      <DishCard
        dish={{ id: 1, name: 'Борщ', kcal: 200 }}
        t={t}
        onChoose={() => {}}
      />
    );

    expect(screen.getByText('Борщ')).toBeInTheDocument();
    expect(screen.getByText('200 ккал')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Выбрать' })).toBeInTheDocument();
  });

  it('shows macros per 100 g when present', () => {
    render(
      <DishCard
        dish={{
          id: 4,
          name: 'Омлет',
          kcal: 350,
          protein_g: 24,
          fat_g: 22,
          carbs_g: 6,
        }}
        t={t}
        onChoose={() => {}}
      />
    );

    expect(
      screen.getByText('350 ккал · на 100 г: Б 24 · Ж 22 · У 6')
    ).toBeInTheDocument();
  });

  it('renders a placeholder icon', () => {
    render(
      <DishCard
        dish={{ id: 2, name: 'Салат', kcal: 100 }}
        t={t}
        onChoose={() => {}}
      />
    );

    expect(screen.queryByRole('img')).not.toBeInTheDocument();
    expect(document.querySelector('.fa-utensils')).not.toBeNull();
  });

  it('calls onChoose with the dish when the button is clicked', () => {
    const onChoose = vi.fn();
    const dish = { id: 3, name: 'Каша', kcal: 90 };
    render(<DishCard dish={dish} t={t} onChoose={onChoose} />);
    fireEvent.click(screen.getByRole('button', { name: 'Выбрать' }));
    expect(onChoose).toHaveBeenCalledWith(dish);
  });
});
