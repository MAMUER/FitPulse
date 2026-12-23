export function planStatusView(status, tFn) {
  if (status === 'ready') {
    return (
      <div className='plan-status ready'>
        <span className='badge'>Готово</span>
        <span>{tFn('План сгенерирован', 'Plan generated')}</span>
      </div>
    );
  }
  if (status === 'failed') {
    return (
      <div className='plan-status failed'>
        <span className='badge'>Ошибка</span>
        <span>
          {tFn('Не удалось сгенерировать план', 'Failed to generate plan')}
        </span>
      </div>
    );
  }
  if (status === 'generating' || status === 'pending') {
    return (
      <div className='plan-status generating'>
        <span className='badge'>Генерация</span>
        <span>{tFn('План готовится', 'Plan is being generated')}</span>
      </div>
    );
  }
  return (
    <div className='plan-status empty'>
      <span className='badge'>Нет плана</span>
      <span>{tFn('План ещё не сгенерирован', 'No plan yet')}</span>
    </div>
  );
}

export function planButtonLabel(planUpdating, planCanUpdate, tFn) {
  if (planUpdating) return tFn('Обновление…', 'Updating…');
  if (!planCanUpdate) return tFn('Доступно через 24 ч', 'Available in 24 h');
  return tFn('Обновить план', 'Update plan');
}
