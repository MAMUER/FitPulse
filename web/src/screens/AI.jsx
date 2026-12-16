import { useCallback, useEffect, useRef } from 'react';
import { useApp } from '../contexts/AppContext';
import * as api from '../services/api';

const MENU_ITEMS = [
  {
    id: 'program_week',
    label: 'Недельная программа',
    en: 'Weekly program',
    icon: 'fas fa-calendar-week',
    prompt:
      'Составь персонализированную программу тренировок и питания на 7 дней. Учитывай опрос, цели, ограничения, аллергии, бюджет, инвентарь и место занятий. Сформируй план на каждый день.',
    type: 'program',
    durationWeeks: 1,
  },
  {
    id: 'program_month',
    label: 'Месячная программа',
    en: 'Monthly program',
    icon: 'fas fa-calendar',
    prompt:
      'Составь персонализированную программу тренировок и питания на 4 недели. Учитывай опрос, цели, ограничения, аллергии, бюджет, инвентарь и место занятий. Сформируй план на каждую неделю.',
    type: 'program',
    durationWeeks: 4,
  },
  {
    id: 'diet',
    label: 'Персонализированная диета',
    en: 'Personalized diet',
    icon: 'fas fa-utensils',
    prompt:
      'Составь персонализированное меню на 7 дней с учётом аллергий, ограничений, типа диеты и бюджета на продукты. Укажи калории и БЖУ для каждого приёма пищи.',
    type: 'diet',
  },
  {
    id: 'hardening',
    label: 'Закаливание',
    en: 'Hardening (cold exposure)',
    icon: 'fas fa-snowflake',
    prompt:
      'Составь план закаливания на 7 дней с учётом уровня подготовки и начальной температуры воды. Укажи ежедневную процедуру, длительность и рекомендации.',
    type: 'procedure',
  },
  {
    id: 'morning',
    label: 'Утренняя зарядка',
    en: 'Morning exercise',
    icon: 'fas fa-sun',
    prompt:
      'Составь план утренней зарядки на 7 дней с учётом длительности и фокуса. Укажи упражнения, повторения и время выполнения.',
    type: 'procedure',
  },
];

const prettyValue = (value) => {
  if (value === null || value === undefined) return '—';
  if (Array.isArray(value)) return value.join(', ');
  if (typeof value === 'object') return JSON.stringify(value);
  return String(value);
};

const renderData = (data, t) => {
  if (!data || typeof data !== 'object') return null;

  if (Array.isArray(data.meals)) {
    return (
      <div className='ai-meals'>
        {(data.goal_label || data.total_kcal) && (
          <p className='muted fs-10'>
            {data.goal_label || ''}
            {data.total_kcal
              ? ` · ${data.total_kcal} ${t('ккал', 'kcal')}`
              : ''}
            {data.water_ml ? ` · ${data.water_ml} мл` : ''}
          </p>
        )}
        {data.meals.map((meal, index) => (
          <div className='ai-meal' key={meal.name || index}>
            <div className='between'>
              <strong>{meal.name || t('Приём пищи', 'Meal')}</strong>
              <span className='muted fs-10'>{meal.time || ''}</span>
            </div>
            {meal.description && (
              <p className='muted fs-10'>{meal.description}</p>
            )}
            <div className='ai-meal-macros'>
              <span>
                {meal.kcal ?? 0} {t('ккал', 'kcal')}
              </span>
              <span>Б {meal.protein_g ?? 0}</span>
              <span>Ж {meal.fat_g ?? 0}</span>
              <span>У {meal.carbs_g ?? 0}</span>
            </div>
          </div>
        ))}
        {data.note && <p className='muted fs-10'>{data.note}</p>}
      </div>
    );
  }

  return (
    <dl className='ai-kv'>
      {Object.entries(data).map(([key, value]) => (
        <div className='ai-kv-row' key={key}>
          <dt>{key.replace(/_/g, ' ')}</dt>
          <dd>{prettyValue(value)}</dd>
        </div>
      ))}
    </dl>
  );
};

const renderBlock = (data, title, t) => {
  if (!data) return null;
  return (
    <div className='ai-block'>
      <div className='ai-block-title'>{title}</div>
      {renderData(data, t)}
    </div>
  );
};

const createEventForDay = async (day, t) => {
  const dateStr = day.training_date ? day.training_date.split('T')[0] : null;
  if (!dateStr) return null;
  try {
    await api.createEvent({
      title: day.training_type || t('Тренировка', 'Training'),
      date: dateStr,
      type: 'training',
      description: `${day.total_duration_minutes} ${t('мин', 'min')} · ${(day.exercises || []).map((e) => e.name).join(', ')}`,
    });
    return 1;
  } catch {
    // Игнорируем ошибки отдельных событий
    return 0;
  }
};

const createCalendarEventsFromWeeks = async (
  weeks,
  loadCalendarEvents,
  notify,
  t
) => {
  let created = 0;
  for (const week of weeks) {
    for (const day of week.days || []) {
      if (day.is_rest_day) continue;
      created += await createEventForDay(day, t);
    }
  }
  if (created > 0) {
    await loadCalendarEvents();
    notify(
      `${created} ${t('событий добавлено в календарь', 'events added to calendar')}`
    );
  }
  return created;
};

export default function Ai() {
  const { state, t, quickAI, loadCalendarEvents, notify, clearChat } = useApp();
  const plan = state.aiPlan;
  const planEventsRef = useRef(null);

  const createCalendarEventsFromPlan = useCallback(
    async (plan, loadCalendarEvents, notify, t) => {
      if (!plan) return;
      const weeks = plan.plan_data?.weeks || [];
      if (weeks.length === 0) return;

      const planKey = JSON.stringify({
        weeks_count: weeks.length,
        first_day: weeks[0]?.days?.[0]?.training_date,
      });
      if (planEventsRef.current === planKey) return;

      await createCalendarEventsFromWeeks(weeks, loadCalendarEvents, notify, t);
      planEventsRef.current = planKey;
    },
    []
  );

  useEffect(() => {
    void createCalendarEventsFromPlan(plan, loadCalendarEvents, notify, t);
  }, [plan, loadCalendarEvents, notify, t, createCalendarEventsFromPlan]);

  const handleMenuItem = async (item) => {
    await quickAI(item.prompt);
  };

  return (
    <section className='ai'>
      <div className='ai-head'>
        <div className='ai-avatar'>
          <i className='fas fa-robot' />
        </div>
        <div>
          <h2>FitPulse AI</h2>
          <span style={{ color: 'var(--blue)', fontSize: 9 }}>
            {t(
              'Тренер · нутрициолог · планировщик',
              'Trainer · nutritionist · planner'
            )}
          </span>
        </div>
        {state.messages?.length > 0 && (
          <button
            type='button'
            className='secondary'
            style={{ marginLeft: 'auto' }}
            onClick={() => {
              clearChat();
            }}
          >
            <i className='fas fa-trash' /> {t('Очистить', 'Clear')}
          </button>
        )}
      </div>

      <section className='card' style={{ marginTop: 17 }}>
        <div className='eyebrow'>{t('УМНЫЙ ПОМОЩНИК', 'SMART ASSISTANT')}</div>
        <h3 style={{ marginTop: 8 }}>
          {t('Что планируем?', 'What are we planning?')}
        </h3>
        <p style={{ marginTop: 5, color: 'var(--muted)', fontSize: 10 }}>
          {t(
            'Выберите действие. Программа и диета будут добавлены в календарь.',
            'Choose an action. Program and diet will be added to calendar.'
          )}
        </p>
        <div className='ai-menu-grid'>
          {MENU_ITEMS.map((item) => (
            <button
              type='button'
              key={item.id}
              className='ai-menu-card'
              onClick={() => handleMenuItem(item)}
            >
              <div className='ai-menu-icon'>
                <i className={item.icon} />
              </div>
              <strong>{t(item.label, item.en)}</strong>
              <span className='ai-menu-hint fs-9 muted'>
                {item.type === 'program'
                  ? t(`${item.label}_hint`, `${item.en}_hint`) || ''
                  : ''}
              </span>
            </button>
          ))}
        </div>
      </section>

      {renderBlock(
        state.aiClassification,
        t('Классификация', 'Classification'),
        t
      )}
      {renderBlock(state.aiPlan, t('План тренировок', 'Training plan'), t)}
      {renderBlock(state.aiDiet, t('План питания', 'Nutrition plan'), t)}
    </section>
  );
}
