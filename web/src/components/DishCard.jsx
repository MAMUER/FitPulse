import React from 'react';

export default function DishCard({ dish, t, macrosLine, onChoose }) {
  return (
    <article className='ai-suggestion'>
      {dish.image_url ? (
        <img src={dish.image_url} alt={dish.name} />
      ) : (
        <div className='ai-suggestion-info'>
          <i className='fas fa-utensils' />
        </div>
      )}
      <div className='ai-suggestion-info'>
        <strong>{dish.name}</strong>
        <small>
          {dish.kcal} {t('ккал', 'kcal')} · {macrosLine(dish)}
        </small>
      </div>
      <button type='button' className='choose' onClick={() => onChoose(dish)}>
        {t('Выбрать', 'Choose')}
      </button>
    </article>
  );
}