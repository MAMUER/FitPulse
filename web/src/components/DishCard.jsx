import React from 'react';

export default function DishCard({ dish, t, onChoose }) {
  const hasMacros = [dish?.protein_g, dish?.fat_g, dish?.carbs_g].some(
    (value) => Number(value) > 0
  );
  const macros = hasMacros
    ? ` · ${t('на 100 г', 'per 100 g')}: ${t('Б', 'P')} ${dish.protein_g ?? 0} · ${t('Ж', 'F')} ${dish.fat_g ?? 0} · ${t('У', 'C')} ${dish.carbs_g ?? 0}`
    : '';
  return (
    <article className='ai-suggestion'>
      <div className='ai-suggestion-info'>
        <i className='fas fa-utensils' />
      </div>
      <div className='ai-suggestion-info'>
        <strong>{dish.name}</strong>
        <small>
          {dish.kcal} {t('ккал', 'kcal')}
          {macros}
        </small>
      </div>
      <button type='button' className='choose' onClick={() => onChoose(dish)}>
        {t('Выбрать', 'Choose')}
      </button>
    </article>
  );
}
