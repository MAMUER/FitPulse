import { useEffect, useState } from 'react';
import { useApp } from '../contexts/AppContext';

export default function Achievements() {
  const { state, t, go, loadAchievements, showAchievement } = useApp();
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let cancelled = false;
    void Promise.resolve(loadAchievements()).finally(() => {
      if (!cancelled) setLoading(false);
    });
    return () => {
      cancelled = true;
    };
  }, [loadAchievements]);

  const achievements =
    state.achievementsBackend && state.achievementsBackend.length > 0
      ? state.achievementsBackend
      : state.achievements || [];

  const isAchievementDone = (item) =>
    Boolean(item?.earnedAt || item?.done || item?.achieved);
  const total = achievements.length;
  const done = achievements.filter(isAchievementDone).length;
  const pct = total > 0 ? Math.round((done / total) * 100) : 0;
  const streak = state.streak || 0;
  const maxStreak = state.maxStreak || 0;

  const renderBody = () => {
    if (loading) {
      return <p className='muted'>{t('Загрузка...', 'Loading...')}</p>;
    }
    if (total === 0) {
      return <p className='muted'>{t('Нет достижений', 'No achievements')}</p>;
    }
    return (
      <div className='grid-2'>
        {achievements.map((achievement, index) => {
          const isDone = isAchievementDone(achievement);
          const icon = achievement.iconUrl || achievement.icon || 'fa-trophy';
          const key = achievement.id ?? achievement.name ?? index;
          const description = achievement.description ?? achievement.desc ?? '';
          return (
            <button
              type='button'
              key={key}
              className={`achievement-card ${isDone ? 'done' : 'locked'}`}
              onClick={() => showAchievement?.(achievement.name)}
            >
              <i className={`fas ${icon}`} />
              <strong>{achievement.name}</strong>
              <small>{description}</small>
            </button>
          );
        })}
      </div>
    );
  };

  return (
    <section className='achievements-page'>
      <div className='page-title'>
        <div className='eyebrow'>FITPULSE ACHIEVEMENTS</div>
        <h2>{t('Достижения', 'Achievements')}</h2>
        <p>
          {t(
            'Награды за тренировки, серию и дисциплину.',
            'Rewards for workouts, streaks and consistency.'
          )}
        </p>
      </div>

      <div className='fp-achievements-summary'>
        <div className='fp-stat'>
          <strong>
            {done}/{total}
          </strong>
          <small>{t('получено', 'unlocked')}</small>
        </div>
        <div className='fp-stat'>
          <strong>{pct}%</strong>
          <small>{t('прогресс', 'progress')}</small>
        </div>
        <div className='fp-stat'>
          <strong>{streak}</strong>
          <small>{t('серия', 'streak')}</small>
        </div>
        <div className='fp-stat'>
          <strong>{maxStreak}</strong>
          <small>{t('рекорд', 'best')}</small>
        </div>
      </div>

      <div className='fp-progress-line'>
        <i style={{ width: `${pct}%` }} />
      </div>

      {renderBody()}

      <button
        type='button'
        className='secondary full'
        onClick={() => go('home')}
      >
        <i className='fas fa-arrow-left' /> {t('Назад', 'Back')}
      </button>
    </section>
  );
}
