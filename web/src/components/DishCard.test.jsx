import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import DishCard from './DishCard';

const t = (ru, _en) => ru;
const macrosLine = (dish) => `Б ${dish.protein} Ж ${dish.fat} У ${dish.carbs}`;

describe('DishCard', () => {
  it('renders dish info and choose action', () => {
    render(
      <DishCard
        dish={{ id: 1, name: 'Борщ', kcal: 200 }}
        t={t}
        macrosLine={macrosLine}
        onChoose={() => {}}
      />
    );

    expect(screen.getByText('Борщ')).toBeInTheDocument();
    expect(screen.getByText('200 kcal · Б 0 г · Ж 0 г · У 0 г')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Выбрать' })).toBeInTheDocument();
  });

  it('renders a placeholder icon', () => {
    render(
      <DishCard
        dish={{ id: 2, name: 'Салат', kcal: 100 }}
        t={t}
        macrosLine={macrosLine}
        onChoose={() => {}}
      />
    );

    expect(screen.queryByRole('img')).not.toBeInTheDocument();
    expect(document.querySelector('.fa-utensils')).not.toBeNull();
  });

  it('calls onChoose with the dish when the button is clicked', () => {
    const onChoose = vi.fn();
    const dish = { id: 3, name: 'Каша', kcal: 90 };
    render(
      <DishCard dish={dish} t={t} macrosLine={macrosLine} onChoose={onChoose} />
    );
    fireEvent.click(screen.getByRole('button', { name: 'Выбрать' }));
    expect(onChoose).toHaveBeenCalledWith(dish);
  });
});