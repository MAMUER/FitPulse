export default function PlanCard({
  planStatus,
  planId,
  planNextUpdate,
  planCanUpdate,
  planUpdating,
  setPlanUpdating,
  requestPlanUpdate,
  t,
  locale,
}) {
  return (
    <section className='plan-card'>
      <div className='plan-card-header'>
        <div className='eyebrow'>{t('МЕСЯЧНЫЙ ПЛАН', 'MONTHLY PLAN')}</div>
        <h3>{t('Тренировочный план', 'Training plan')}</h3>
      </div>
      <div className='plan-card-body'>
        {planStatus === 'ready' && planId ? (
          <>
            {planStatusView(planStatus, t)}
            <div className='plan-actions'>
              <button
                type='button'
                className='secondary'
                disabled={!planCanUpdate || planUpdating}
                onClick={async () => {
                  setPlanUpdating(true);
                  try {
                    await requestPlanUpdate();
                  } finally {
                    setPlanUpdating(false);
                  }
                }}
              >
                {planButtonLabel(planUpdating, planCanUpdate, t)}
              </button>
            </div>
          </>
        ) : (
          planStatusView(planStatus, t)
        )}
        {planNextUpdate && (
          <small className='muted'>
            {t('Следующее обновление', 'Next update')}:{' '}
            {new Date(planNextUpdate).toLocaleString(locale, {
              day: 'numeric',
              month: 'short',
              hour: '2-digit',
              minute: '2-digit',
            })}
          </small>
        )}
      </div>
    </section>
  );
}

function planStatusView(status, tFn) {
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

function planButtonLabel(planUpdating, planCanUpdate, tFn) {
  if (planUpdating) return tFn('Обновление…', 'Updating…');
  if (!planCanUpdate) return tFn('Доступно через 24 ч', 'Available in 24 h');
  return tFn('Обновить план', 'Update plan');
}
