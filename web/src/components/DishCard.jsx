import React from 'react';

export default function DishCard({ dish, t, macrosLine, onChoose }) {
  return (
    <article className='ai-suggestion'>
      <div className='ai-suggestion-info'>
        <i className='fas fa-utensils' />
      </div>
      <div className='ai-suggestion-info'>
        <strong>{dish.name}</strong>
        <small>
          {dish.kcal} {t('ккал', 'kcal')} В· {macrosLine(dish)}
        </small>
      </div>
      <button type='button' className='choose' onClick={() => onChoose(dish)}>
        {t('Выбрать', 'Choose')}
      </button>
    </article>
  );
}