import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import DishCard from './DishCard';

const t = (ru, _en) => ru;
const macrosLine = (dish) => `Б ${dish.protein} Ж ${dish.fat} У ${dish.carbs}`;

describe('DishCard', () => {
  it('renders an image when image_url is present', () => {
    render(
      <DishCard
        dish={{ id: 1, name: 'Борщ', kcal: 200, image_url: 'borsch.jpg' }}
        t={t}
        macrosLine={macrosLine}
        onChoose={vi.fn()}
      />
    );
    const img = screen.getByRole('img', { name: 'Борщ' });
    expect(img).toHaveAttribute('src', 'borsch.jpg');
  });

  it('renders a placeholder icon when image_url is missing', () => {
    const { container } = render(
      <DishCard
        dish={{ id: 2, name: 'Салат', kcal: 120 }}
        t={t}
        macrosLine={macrosLine}
        onChoose={vi.fn()}
      />
    );
    expect(container.querySelector('img')).toBeNull();
    expect(container.querySelector('.fa-utensils')).not.toBeNull();
    expect(screen.getByText('Салат')).toBeInTheDocument();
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