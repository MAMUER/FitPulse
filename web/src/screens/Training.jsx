import { useEffect, useState } from 'react';
import WorkoutSession from '../components/WorkoutSession';
import { useApp } from '../contexts/AppContext';

function planStatusView(status, t) {
  if (status === 'ready') {
    return (
      <div className='plan-status ready'>
        <span className='badge'>Готово</span>
        <span>{t('План сгенерирован', 'Plan generated')}</span>
      </div>
    );
  }
  if (status === 'failed') {
    return (
      <div className='plan-status failed'>
        <span className='badge'>Ошибка</span>
        <span>
          {t('Не удалось сгенерировать план', 'Failed to generate plan')}
        </span>
      </div>
    );
  }
  if (status === 'generating' || status === 'pending') {
    return (
      <div className='plan-status generating'>
        <span className='badge'>Генерация</span>
        <span>{t('План готовится', 'Plan is being generated')}</span>
      </div>
    );
  }
  return (
    <div className='plan-status empty'>
      <span className='badge'>Нет плана</span>
      <span>{t('План ещё не сгенерирован', 'No plan yet')}</span>
    </div>
  );
}

function planButtonLabel(planUpdating, planCanUpdate, t) {
  if (planUpdating) return t('Обновление…', 'Updating…');
  if (!planCanUpdate) return t('Доступно через 24 ч', 'Available in 24 h');
  return t('Обновить план', 'Update plan');
}

export default function Training() {
  const {
    state,
    t,
    canEdit,
    formatRelativeDate,
    startWorkout,
    toggleWorkout,
    setTrainingPeriod,
    loadTrainingPlans,
    generatePlan,
    customExercises,
    addCustomExercise,
    removeCustomExercise,
    quickAI,
    go,
    loadPlanStatus,
    requestPlanUpdate,
  } = useApp();

  const [exerciseName, setExerciseName] = useState('');
  const [exerciseSets, setExerciseSets] = useState('');
  const [activeWorkout, setActiveWorkout] = useState(null);
  const [planUpdating, setPlanUpdating] = useState(false);

  const planStatus = state.planStatus || null;
  const planId = state.planId || null;
  const planNextUpdate = state.planNextUpdate || null;
  const planCanUpdate = Boolean(state.planCanUpdate);

  const profileComplete = Boolean(
    state.profile?.age && state.profile?.weight_kg && state.profile?.height_cm
  );

  useEffect(() => {
    loadTrainingPlans();
    void loadPlanStatus();
  }, [loadTrainingPlans, loadPlanStatus]);
  const period = state.trainingPeriod || 'day';
  const data = state.trainingData?.[period] || {
    completed: 0,
    goal: 0,
    calories: 0,
    minutes: 0,
    workouts: [],
  };

  const completedCount = data.completed || 0;
  const goalCount = data.goal || 0;
  const realCalories = data.calories || 0;
  const realMinutes = data.minutes || 0;
  const workoutNames = data.workouts || [];
  const percentage = goalCount
    ? Math.min(100, Math.round((completedCount / goalCount) * 100))
    : 0;
  const completedWorkouts = state.completedWorkouts || [];
  const exercises = customExercises || [];
  const plans = state.trainingPlans || [];
  const cardPlans = plans.flatMap((plan) => {
    if (Array.isArray(plan.title) || Array.isArray(plan.level)) {
      return [plan];
    }
    const pd = plan.plan_data || {};
    let days = [];
    if (Array.isArray(pd.days)) {
      days = pd.days;
    } else if (Array.isArray(pd.workouts)) {
      days = pd.workouts;
    }
    return days.map((day, i) => {
      const ex = Array.isArray(day.exercises) ? day.exercises : [];
      return {
        id: `${plan.id ?? plan.plan_id ?? 'plan'}-${i}`,
        title: [
          day.title || day.name || `День ${i + 1}`,
          day.title || day.name || `Day ${i + 1}`,
        ],
        level: [
          day.level || plan.training_goal || 'Средний уровень',
          day.level || plan.training_goal || 'Medium',
        ],
        duration: String(day.duration || ''),
        calories: Number(day.calories) || 0,
        time: day.time || '',
        offset: i,
        exercises: ex.map((e) =>
          Array.isArray(e)
            ? [String(e[0] ?? ''), String(e[1] ?? '')]
            : [String(e), '']
        ),
      };
    });
  });

  const addExercise = () => {
    const name = exerciseName.trim();
    const sets = exerciseSets.trim();
    if (!name || !sets || !addCustomExercise) return;
    addCustomExercise({ name, sets });
    setExerciseName('');
    setExerciseSets('');
  };

  return (
    <section className='training'>
      {!profileComplete && (
        <p className='muted'>
          {t(
            'Чтобы сгенерировать план, укажите возраст, рост и вес в профиле.',
            'Add your age, height and weight to generate a plan.'
          )}{' '}
          <button type='button' className='link' onClick={() => go('profile')}>
            {t('Открыть профиль', 'Open profile')}
          </button>
        </p>
      )}
      <div className='page-title'>
        <div className='eyebrow'>ADAPTIVE TRAINING</div>
        <h2>{t('Тренировки', 'Training')}</h2>
        <p>
          {t(
            'Дата, время, интервалы, упражнения и расход калорий.',
            'Date, time, intervals, exercises and calorie burn.'
          )}
        </p>
      </div>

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
              {new Date(planNextUpdate).toLocaleString(
                state.language === 'en' ? 'en-US' : 'ru-RU',
                {
                  day: 'numeric',
                  month: 'short',
                  hour: '2-digit',
                  minute: '2-digit',
                }
              )}
            </small>
          )}
        </div>
      </section>

      <section className='fp-training-panel'>
        <h3>{t('План тренировок', 'Training plan')}</h3>
        <div className='fp-period-tabs'>
          {[
            ['day', t('День', 'Day')],
            ['week', t('Неделя', 'Week')],
            ['month', t('Месяц', 'Month')],
          ].map(([key, label]) => (
            <button
              type='button'
              key={key}
              className={period === key ? 'active' : ''}
              onClick={() => setTrainingPeriod(key)}
            >
              {label}
            </button>
          ))}
        </div>
        <div className='fp-main-number'>
          <div>
            <strong>
              {completedCount}/{goalCount}
            </strong>
            <small>{t('выполнено тренировок', 'workouts completed')}</small>
          </div>
          <small>
            {realCalories} {t('ккал', 'kcal')}
          </small>
        </div>
        <div className='fp-progress-line'>
          <i style={{ width: `${percentage}%` }} />
        </div>
        <div className='fp-stats'>
          <div className='fp-stat'>
            <strong>{realMinutes}</strong>
            <small>{t('минут', 'minutes')}</small>
          </div>
          <div className='fp-stat'>
            <strong>{realCalories}</strong>
            <small>{t('ккал', 'kcal')}</small>
          </div>
          <div className='fp-stat'>
            <strong>{goalCount}</strong>
            <small>{t('цель', 'goal')}</small>
          </div>
        </div>
        <div className='fp-training-list'>
          {workoutNames.map((workout, index) => (
            <div className='fp-training-item' key={`${workout}-${index}`}>
              <i
                className={`fas ${
                  index < completedCount ? 'fa-circle-check' : 'fa-circle'
                }`}
              />
              <div>
                <strong>{workout}</strong>
                <small>
                  {index < completedCount
                    ? t('Выполнено', 'Completed')
                    : t('Запланировано', 'Scheduled')}
                </small>
              </div>
              {index < completedCount ? <span>+40 XP</span> : null}
            </div>
          ))}
        </div>
      </section>

      <div className='section'>
        <h3>{t('Мой план', 'My plan')}</h3>
      </div>
      {cardPlans.map((workout) => {
        const title = Array.isArray(workout.title)
          ? t(...workout.title)
          : String(
              workout.title ?? workout.name ?? workout.training_goal ?? ''
            );
        const level = Array.isArray(workout.level)
          ? t(...workout.level)
          : String(workout.level ?? '');
        const exercises = Array.isArray(workout.exercises)
          ? workout.exercises
          : [];
        const completed = completedWorkouts.includes(title);
        const open = state.selectedWorkout === workout.id;
        return (
          <article
            className={`workout-card ${open ? 'open' : ''} ${
              completed ? 'completed' : ''
            }`}
            key={workout.id}
          >
            <div className='workout-title'>
              <strong>
                {completed ? '✓ ' : ''}
                {title}
              </strong>
              <small>{workout.time}</small>
            </div>
            <p style={{ marginTop: 5, color: 'var(--muted)', fontSize: 9 }}>
              {formatRelativeDate(workout.offset, state.language)}
            </p>
            <div className='workout-meta'>
              <span>
                <i className='fas fa-clock' /> {workout.duration}
              </span>
              <span>
                <i className='fas fa-fire' /> {workout.calories}{' '}
                {t('ккал', 'kcal')}
              </span>
              <span>
                <i className='fas fa-signal' /> {level}
              </span>
            </div>
            <div className='interval'>
              <div>
                <b>45</b>
                <small>{t('сек работа', 'sec work')}</small>
              </div>
              <div>
                <b>20</b>
                <small>{t('сек отдых', 'sec rest')}</small>
              </div>
              <div>
                <b>{exercises.length}</b>
                <small>{t('упражнений', 'exercises')}</small>
              </div>
            </div>
            <div className='exercise-list'>
              {exercises.map((exercise) => {
                const exName = Array.isArray(exercise)
                  ? exercise[0]
                  : String(exercise);
                const exDesc = Array.isArray(exercise) ? exercise[1] : '';
                const exWeight =
                  Array.isArray(exercise) && exercise.length > 2
                    ? exercise[2]
                    : '';
                return (
                  <div className='exercise' key={exName}>
                    <strong>{exName}</strong>
                    <span>{exDesc}</span>
                    {exWeight && (
                      <span className='exercise-weight'>
                        <i className='fas fa-weight' /> {exWeight}
                      </span>
                    )}
                  </div>
                );
              })}
            </div>
            <div className='form-row'>
              <button
                type='button'
                className='secondary'
                onClick={() => toggleWorkout(workout.id)}
              >
                <i className='fas fa-list' /> {t('Упражнения', 'Exercises')}
              </button>
              {completed ? (
                <button type='button' className='secondary' disabled>
                  <i className='fas fa-check' /> {t('Выполнено', 'Completed')}
                </button>
              ) : (
                canEdit && (
                  <button
                    type='button'
                    className='primary'
                    onClick={() =>
                      setActiveWorkout({
                        title,
                        exercises,
                      })
                    }
                  >
                    <i className='fas fa-play' /> {t('Начать', 'Start')}
                  </button>
                )
              )}
            </div>
          </article>
        );
      })}

      <div className='section'>
        <div className='between'>
          <h3>{t('Планы FitPulse', 'FitPulse plans')}</h3>
          <button
            type='button'
            className='secondary'
            disabled={!profileComplete}
            title={
              profileComplete
                ? undefined
                : t(
                    'Заполните возраст, рост и вес в профиле',
                    'Add age, height and weight to your profile'
                  )
            }
            onClick={() => generatePlan({ durationWeeks: 4 })}
          >
            {profileComplete
              ? t('Сгенерировать план', 'Generate plan')
              : t('Заполните профиль', 'Complete profile')}
          </button>
        </div>
      </div>
      {plans.length > 0 && (
        <section className='card'>
          {plans.map((plan, index) => (
            <div className='body-row' key={plan.id || index}>
              <span>
                {Array.isArray(plan.title)
                  ? (plan.title[0] ?? `#${index + 1}`)
                  : plan.title || plan.name || `#${index + 1}`}
              </span>
              <b>
                {plan.duration_weeks || plan.durationWeeks || ''}{' '}
                {t('нед.', 'wk')}
              </b>
            </div>
          ))}
        </section>
      )}

      <div className='section'>
        <h3>{t('Правила и гигиена', 'Rules and hygiene')}</h3>
      </div>
      <div className='grid-2'>
        <div className='fp-instructions' style={{ marginTop: 6 }}>
          <strong>
            <i
              className='fas fa-info-circle'
              style={{ color: 'var(--blue)' }}
            />{' '}
            {t('Правила в зале', 'Gym rules')}
          </strong>
          <p style={instructionTextStyle}>
            {t(
              '1. Разминка 5–10 мин (кардио + суставная гимнастика).\n2. Силовая тренировка: 3–4 подхода по 8–12 повторений на каждую группу мышц.\n3. Заминка: растяжка 5–10 мин.\n4. Пейте воду во время тренировки (по глотку каждые 15 мин).\n5. Используйте правильную технику, не гонитесь за весом.',
              '1. Warm-up 5–10 min (cardio + joint gymnastics).\n2. Strength training: 3–4 sets of 8–12 reps per muscle group.\n3. Cool-down: stretching 5–10 min.\n4. Drink water during workout (a sip every 15 min).\n5. Use proper technique, do not chase weight.'
            )}
          </p>
        </div>
        <div className='fp-instructions' style={{ marginTop: 6 }}>
          <strong>
            <i
              className='fas fa-info-circle'
              style={{ color: 'var(--blue)' }}
            />{' '}
            {t('Правила в бассейне', 'Pool rules')}
          </strong>
          <p style={instructionTextStyle}>
            {t(
              '1. Разминка на суше: 5 мин (махи, наклоны).\n2. В воде: 5 мин спокойного плавания для разогрева.\n3. Основная часть: интервалы (например, 4×50 м кролем с отдыхом 30 сек).\n4. Заминка: 5 мин спокойного плавания брассом.\n5. После бассейна: душ и растяжка.',
              '1. Warm-up on land: 5 min (arm swings, bends).\n2. In water: 5 min easy swimming to warm up.\n3. Main part: intervals (e.g. 4×50 m front crawl with 30 sec rest).\n4. Cool-down: 5 min easy breaststroke.\n5. After pool: shower and stretching.'
            )}
          </p>
        </div>
      </div>
      <div className='fp-instructions' style={{ marginTop: 6 }}>
        <strong>
          <i className='fas fa-info-circle' style={{ color: 'var(--blue)' }} />{' '}
          {t('Гигиена', 'Hygiene')}
        </strong>
        <p style={instructionTextStyle}>
          {t(
            '1. Всегда принимайте душ до и после тренировки.\n2. Используйте индивидуальное полотенце и тапочки в бассейне.\n3. Дезинфицируйте инвентарь после использования.\n4. Следите за чистотой спортивной одежды.\n5. Не занимайтесь при плохом самочувствии.',
            '1. Always shower before and after workout.\n2. Use your own towel and flip-flops in the pool.\n3. Disinfect equipment after use.\n4. Keep your sportswear clean.\n5. Do not exercise when feeling unwell.'
          )}
        </p>
      </div>
      <div className='fp-instructions' style={{ marginTop: 6 }}>
        <strong>
          <i className='fas fa-info-circle' style={{ color: 'var(--blue)' }} />{' '}
          {t('Зарядка и закаливание', 'Morning exercise and hardening')}
        </strong>
        <p style={instructionTextStyle}>
          {t(
            'Утренняя зарядка: 5–10 минут лёгких упражнений сразу после пробуждения — махи руками, наклоны, приседания, выпады. Помогает разбудить организм и настроиться на день.\n\nЗакаливание: начинайте с прохладного обтирания или душа (не ниже 25 °C), постепенно понижая температуру. Дышите ровно, не переохлаждайтесь. Если есть противопоказания — проконсультируйтесь с врачом.',
            'Morning exercise: 5–10 min of light exercise right after waking up — arm swings, bends, squats, lunges. Helps wake up the body and tune into the day.\n\nHardening: start with cool rubbing or shower (not below 25 °C), gradually lowering temperature. Breathe evenly, do not overcool. If you have contraindications, consult a doctor.'
          )}
        </p>
      </div>

      <div className='section'>
        <h3>{t('Добавить своё упражнение', 'Add your own exercise')}</h3>
      </div>
      {exercises.length > 0 && (
        <section className='card'>
          <div className='eyebrow'>{t('МОИ УПРАЖНЕНИЯ', 'MY EXERCISES')}</div>
          {exercises.map((exercise, index) => (
            <div className='body-row' key={`${exercise.name}-${index}`}>
              <strong>{exercise.name}</strong>
              <span>{exercise.sets}</span>
              <button
                type='button'
                className='icon'
                aria-label={t('Удалить упражнение', 'Delete exercise')}
                onClick={() => removeCustomExercise(index)}
              >
                <i className='fas fa-trash' />
              </button>
            </div>
          ))}
        </section>
      )}
      <section className='card form-card'>
        <label htmlFor='customExerciseName'>
          {t('Название упражнения', 'Exercise name')}
        </label>
        <input
          id='customExerciseName'
          value={exerciseName}
          onChange={(event) => setExerciseName(event.target.value)}
          placeholder={t(
            'Например, приседания с гантелей',
            'E.g. squats with dumbbells'
          )}
        />
        <label htmlFor='customExerciseSets'>
          {t('Подходы × Повторения', 'Sets × Reps')}
        </label>
        <input
          id='customExerciseSets'
          value={exerciseSets}
          onChange={(event) => setExerciseSets(event.target.value)}
          placeholder='4 × 12'
        />
        <div className='form-row'>
          {canEdit && (
            <button type='button' className='secondary' onClick={addExercise}>
              {t('Добавить', 'Add')}
            </button>
          )}
          <button
            type='button'
            className='primary'
            onClick={() => {
              quickAI(
                t('Предложи упражнение для дома', 'Suggest a home exercise')
              );
            }}
          >
            <i className='fas fa-robot' /> {t('Спросить AI', 'Ask AI')}
          </button>
        </div>
      </section>

      {activeWorkout && (
        <WorkoutSession
          workout={activeWorkout}
          t={t}
          onClose={() => setActiveWorkout(null)}
          onFinish={() => startWorkout(activeWorkout.title)}
        />
      )}
    </section>
  );
}

const instructionTextStyle = {
  marginTop: 4,
  color: 'var(--muted)',
  fontSize: 10,
  lineHeight: 1.5,
  whiteSpace: 'pre-line',
};
