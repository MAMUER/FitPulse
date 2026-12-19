import { useEffect, useRef, useState } from 'react';
import Modal from '../components/Modal';
import FriendRequestRow from '../components/FriendRequestRow';
import MonthSwitcher from '../components/MonthSwitcher';
import WaterTracker from '../components/WaterTracker';
import { useApp } from '../contexts/AppContext';
import { createBiometrics } from '../utils/biometrics';

const WEEKDAYS = {
  ru: ['РџРЅ', 'Р’С‚', 'РЎСЂ', 'Р§С‚', 'РџС‚', 'РЎР±', 'Р’СЃ'],
  en: ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'],
};

export const METRICS = [
  {
    key: 'pulse',
    icon: 'fa-heart-pulse',
    unit: 'bpm',
    label: ['Пульс', 'Pulse'],
    color: 'var(--red)',
  },
  {
    key: 'sleep',
    icon: 'fa-moon',
    unit: ['часа', 'hours'],
    label: ['Сон', 'Sleep'],
    color: 'var(--purple)',
  },
  {
    key: 'oxygen',
    icon: 'fa-lungs',
    unit: '%',
    label: ['Кислород', 'Oxygen'],
    color: 'var(--blue)',
  },
  {
    key: 'stress',
    icon: 'fa-brain',
    unit: ['уровень', 'level'],
    label: ['Стресс', 'Stress'],
    color: 'var(--orange)',
  },
];

export default function Home() {
  const {
    state,
    t,
    getMonthName,
    go,
    toggleTheme,
    openMetric,
    changeCalendar,
    openCalendarPage,
    openStory,
    showAllStories,
    closeStory,
    nextStory,
    prevStory,
    loadBiometrics,
    loadTrainingPlans,
    loadAchievements,
    loadProgress,
    nextHack,
    loadFriendRequests,
    respondFriendRequest,
  } = useApp();
  const storyStrip = useRef(null);
  const [activeStory, setActiveStory] = useState(0);
  const [notifOpen, setNotifOpen] = useState(false);

  useEffect(() => {
    if (state.authenticated === false) return;
    loadBiometrics();
    loadTrainingPlans();
    loadAchievements();
    loadProgress();
    loadFriendRequests();
  }, [
    state.authenticated,
    loadBiometrics,
    loadTrainingPlans,
    loadAchievements,
    loadProgress,
    loadFriendRequests,
  ]);

  const friendRequests = state.friendRequests || [];
  const hasUnread = friendRequests.length > 0;

  useEffect(() => {
    const timer = setInterval(() => nextHack(), 10000);
    return () => clearInterval(timer);
  }, [nextHack]);

  const profileName = state.profile?.name || '';
  const stories = state.stories || [];
  const storySeen = state.storySeen || [];
  const now = new Date();
  const monthIndex = state.calendarMonthIndex ?? now.getMonth();
  const year = state.calendarYear ?? now.getFullYear();
  const firstDay = new Date(year, monthIndex, 1);
  const startOffset = (firstDay.getDay() + 6) % 7;
  const daysInMonth = new Date(year, monthIndex + 1, 0).getDate();
  const calendarEvents = state.calendarEvents || {};
  const today = now.getDate();
  const bioRecords = state.biometrics || [];
  const { latestOf, fmt } = createBiometrics(bioRecords);
  const metricValue = (key) => {
    switch (key) {
      case 'pulse':
        return fmt(latestOf('heart_rate', 'heart', 'pulse'));
      case 'sleep':
        return fmt(latestOf('sleep', 'sleep_hours'), 1);
      case 'oxygen':
        return fmt(latestOf('spo2', 'oxygen'));
      case 'stress':
        return fmt(latestOf('stress'));
      default:
        return 'вЂ”';
    }
  };
  const stepsVal = fmt(latestOf('steps', 'step_count', 'С€Р°РіРё'));
  const kcalVal = fmt(latestOf('calories', 'kcal', 'calories_burned'));
  const sleepVal = fmt(latestOf('sleep', 'sleep_hours'), 1);
  const workoutMinVal =
    state.trainingMinutes != null ? fmt(state.trainingMinutes) : 'вЂ”';
  const stressVal = latestOf('stress');
  const readinessScore =
    stressVal != null ? Math.max(0, 100 - Number(stressVal)) : 'вЂ”';

  const scrollStories = (direction) => {
    if (stories.length === 0) return;
    setActiveStory((i) => (i + direction + stories.length) % stories.length);
  };

  const openMonth = () => {
    openCalendarPage(true);
    go('calendar');
  };

  const selectedStoryIndex = stories.indexOf(state.selectedStory);

  return (
    <section className='home'>
      <header className='topbar'>
        <div>
          <div className='eyebrow'>FITPULSE В· {t('РЎР•Р“РћР”РќРЇ', 'TODAY')}</div>
          <h1 className='profile-greeting-title'>
            {t('РџСЂРёРІРµС‚', 'Hello')}
            {profileName ? `, ${profileName}` : '!'}
          </h1>
        </div>
        <div className='row' style={{ gap: 7 }}>
          <button
            type='button'
            className={`notification${hasUnread ? ' has-unread' : ''}`}
            aria-label={t('РЈРІРµРґРѕРјР»РµРЅРёСЏ', 'Notifications')}
            onClick={() => setNotifOpen(true)}
          >
            <i className='fas fa-bell' />
          </button>
          <button
            type='button'
            className='icon'
            aria-label={t('РЎРјРµРЅРёС‚СЊ С‚РµРјСѓ', 'Toggle theme')}
            onClick={toggleTheme}
          >
            <i
              className={`fas ${state.theme === 'dark' ? 'fa-sun' : 'fa-moon'}`}
            />
          </button>
          <button
            type='button'
            className='photo'
            aria-label={t('РџСЂРѕС„РёР»СЊ', 'Profile')}
            onClick={() => go('profile')}
          >
            {state.profileImage ? (
              <img src={state.profileImage} alt='' />
            ) : (
              profileName[0] || 'РЇ'
            )}
          </button>
        </div>
      </header>

      {!state.surveyCompleted && (
        <div className='guest-banner'>
          <strong>
            {t(
              'РџРµСЂСЃРѕРЅР°Р»РёР·Р°С†РёСЏ РЅРµ Р·Р°РІРµСЂС€РµРЅР°',
              'Personalization is not complete'
            )}
          </strong>
          <span className='muted'>
            {t(
              'FitPulse РїРѕРєР° РёСЃРїРѕР»СЊР·СѓРµС‚ Р±Р°Р·РѕРІС‹Рµ СЂРµРєРѕРјРµРЅРґР°С†РёРё. Р—Р°РІРµСЂС€РёС‚Рµ РѕРїСЂРѕСЃ, С‡С‚РѕР±С‹ СѓС‡РёС‚С‹РІР°С‚СЊ РІР°С€Рё С†РµР»Рё, РѕРіСЂР°РЅРёС‡РµРЅРёСЏ Рё РїСЂРµРґРїРѕС‡С‚РµРЅРёСЏ.',
              'FitPulse is using basic recommendations. Complete the survey to account for your goals, restrictions and preferences.'
            )}
          </span>
          <button
            type='button'
            className='secondary full'
            style={{ marginTop: 8 }}
            onClick={() => go('survey')}
          >
            {t('РџСЂРѕРґРѕР»Р¶РёС‚СЊ РѕРїСЂРѕСЃ', 'Continue survey')}
          </button>
        </div>
      )}

      <section className='hero'>
        <div className='eyebrow'>FITPULSE DAILY RHYTHM</div>
        <h2>{t('Р“РѕС‚РѕРІ Рє РґРІРёР¶РµРЅРёСЋ', 'Ready to move')}</h2>
        <p>
          {t(
            'РЎРµРіРѕРґРЅСЏ С‚РµР»Рѕ РіРѕС‚РѕРІРѕ Рє СЃРёР»РѕРІРѕР№ РЅР°РіСЂСѓР·РєРµ Рё РїРѕР»РЅРѕС†РµРЅРЅРѕРјСѓ РІРѕСЃСЃС‚Р°РЅРѕРІР»РµРЅРёСЋ.',
            'Today your body is ready for strength training and full recovery.'
          )}
        </p>
        <button
          type='button'
          className='primary'
          onClick={() => go('training')}
        >
          {t('РќР°С‡Р°С‚СЊ С‚СЂРµРЅРёСЂРѕРІРєСѓ', 'Start workout')}{' '}
          <i className='fas fa-arrow-right' />
        </button>
        <div className='readiness'>
          <span>{readinessScore}</span>
        </div>
      </section>

      <div className='between section'>
        <h3>{t('РСЃС‚РѕСЂРёРё', 'Stories')}</h3>
        <button type='button' className='link' onClick={showAllStories}>
          {t('Р’СЃРµ РёСЃС‚РѕСЂРёРё', 'All stories')}
        </button>
      </div>
      <div className='fp-story-carousel'>
        <button
          type='button'
          className='fp-story-arrow left'
          aria-label={t('РџСЂРµРґС‹РґСѓС‰РёРµ РёСЃС‚РѕСЂРёРё', 'Previous stories')}
          onClick={() => scrollStories(-1)}
        >
          <i className='fas fa-chevron-left' />
        </button>
        <div className='fp-story-strip' ref={storyStrip}>
          {stories[activeStory] && (
            <button
              type='button'
              key={stories[activeStory].id || stories[activeStory].title}
              className={`fp-story-card ${storySeen[activeStory] ? 'seen' : ''}`}
              style={{ backgroundImage: `url('${stories[activeStory].image}')` }}
              onClick={() => openStory(activeStory)}
            >
              <strong>{stories[activeStory].title}</strong>
              <small>{stories[activeStory].description}</small>
            </button>
          )}
        </div>
        <button
          type='button'
          className='fp-story-arrow right'
          aria-label={t('РЎР»РµРґСѓСЋС‰РёРµ РёСЃС‚РѕСЂРёРё', 'Next stories')}
          onClick={() => scrollStories(1)}
        >
          <i className='fas fa-chevron-right' />
        </button>
      </div>

      <div className='between section'>
        <h3>{t('Р‘РёРѕСЂРёС‚Рј СЃРµРіРѕРґРЅСЏ', 'Biorhythm today')}</h3>
        <button type='button' className='link' onClick={() => go('body')}>
          {t('РћС‚РєСЂС‹С‚СЊ РІСЃС‘', 'View all')}
        </button>
      </div>
      <section className='metrics'>
        {METRICS.map((metric) => (
          <button
            type='button'
            key={metric.key}
            className='card metric'
            style={{ '--metric-color': metric.color }}
            onClick={() => openMetric(metric.key)}
          >
            <i className={`fas ${metric.icon}`} />
            <strong>{metricValue(metric.key)}</strong>
            <small>
              {Array.isArray(metric.unit) ? t(...metric.unit) : metric.unit}
            </small>
            <p>{t(...metric.label)}</p>
          </button>
        ))}
      </section>

      <div className='between section'>
        <h3>{t('РљР°Р»РµРЅРґР°СЂСЊ', 'Calendar')}</h3>
        <button type='button' className='link' onClick={openMonth}>
          {t('Р’СЃРµ РґРЅРё', 'All days')}
        </button>
      </div>
      <section className='card'>
        <MonthSwitcher
          label={`${getMonthName(monthIndex)} ${year}`}
          onPrev={() => changeCalendar(-1)}
          onNext={() => changeCalendar(1)}
        />
        <div className='week' style={{ marginTop: 10 }}>
          {(WEEKDAYS[state.language] || WEEKDAYS.ru).map((weekday) => (
            <div className='day' key={weekday}>
              {weekday}
            </div>
          ))}
        </div>
        <div className='month home-month'>
          {Array.from({ length: startOffset }, (_, index) => (
            <span className='muted' key={`empty-${index}`} />
          ))}
          {Array.from({ length: daysInMonth }, (_, index) => {
            const day = index + 1;
            const dateKey = `${year}-${String(monthIndex + 1).padStart(2, '0')}-${String(day).padStart(2, '0')}`;
            const hasEvent = (calendarEvents[dateKey] || []).length > 0;
            const isToday =
              day === today &&
              monthIndex === now.getMonth() &&
              year === now.getFullYear();
            return (
              <button
                type='button'
                key={day}
                className={`${hasEvent ? 'has-event' : ''} ${isToday ? 'active' : ''}`}
                aria-label={`${t('РћС‚РєСЂС‹С‚СЊ РґРµРЅСЊ', 'Open day')} ${day}`}
                onClick={openMonth}
              >
                {day}
              </button>
            );
          })}
        </div>
      </section>

      <div className='between section'>
        <h3>{t('РђРєС‚РёРІРЅРѕСЃС‚СЊ СЃРµРіРѕРґРЅСЏ', "Today's activity")}</h3>
        <button type='button' className='link' onClick={() => go('body')}>
          {t('РџРѕРґСЂРѕР±РЅРµРµ', 'Details')}
        </button>
      </div>
      <section className='card'>
        <div className='legend'>
          <span>
            <i className='fas fa-circle' style={{ color: 'var(--green)' }} />
            {stepsVal} {t('С€Р°Рі', 'steps')}
          </span>
          <span>
            <i className='fas fa-circle' style={{ color: 'var(--blue)' }} />
            {kcalVal} {t('РєРєР°Р»', 'kcal')}
          </span>
          <span>
            <i className='fas fa-circle' style={{ color: 'var(--orange)' }} />
            {workoutMinVal} {t('РјРёРЅ С‚СЂРµРЅРёСЂРѕРІРєРё', 'min workout')}
          </span>
          <span>
            <i className='fas fa-circle' style={{ color: 'var(--purple)' }} />
            {sleepVal} {t('С‡ СЃРЅР°', 'h sleep')}
          </span>
        </div>
      </section>

      <WaterTracker />

      <div className='section'>
        <h3>{t('Р›Р°Р№С„С…Р°Рє', 'Life hack')}</h3>
      </div>
      {(() => {
        const hacks = state.hackList || [];
        const hack = hacks[(state.hackIndex || 0) % (hacks.length || 1)];
        if (!hack) return null;
        return (
          <div className='fp-hack'>
            <strong>
              <i
                className={`fas ${hack[0]}`}
                style={{ color: 'var(--gold)' }}
              />{' '}
              {hack[1]}
            </strong>
            <p>{hack[2]}</p>
            <button
              type='button'
              aria-label={t('РЎР»РµРґСѓСЋС‰РёР№ Р»Р°Р№С„С…Р°Рє', 'Next tip')}
              onClick={nextHack}
            >
              <i className='fas fa-arrow-right' />
            </button>
          </div>
        );
      })()}

      {state.selectedStory && (
        <div className='fp-story-viewer'>
          <button
            type='button'
            tabIndex={-1}
            className='fp-modal-backdrop'
            onClick={closeStory}
          />
          <dialog
            open
            className='fp-story-view fp-dialog'
            aria-label={state.selectedStory.title}
            style={{ backgroundImage: `url('${state.selectedStory.image}')` }}
          >
            <div className='fp-story-progress'>
              {stories.map((story, index) => (
                <i
                  key={story.id || story.title}
                  className={index <= selectedStoryIndex ? 'active' : ''}
                />
              ))}
            </div>
            <button
              type='button'
              className='fp-story-close'
              aria-label={t('Р—Р°РєСЂС‹С‚СЊ РёСЃС‚РѕСЂРёСЋ', 'Close story')}
              onClick={closeStory}
            >
              Г—
            </button>
            <button
              type='button'
              className='fp-story-view-arrow left'
              aria-label={t('РџСЂРµРґС‹РґСѓС‰Р°СЏ РёСЃС‚РѕСЂРёСЏ', 'Previous story')}
              onClick={prevStory}
            >
              <i className='fas fa-chevron-left' />
            </button>
            <button
              type='button'
              className='fp-story-view-arrow right'
              aria-label={t('РЎР»РµРґСѓСЋС‰Р°СЏ РёСЃС‚РѕСЂРёСЏ', 'Next story')}
              onClick={nextStory}
            >
              <i className='fas fa-chevron-right' />
            </button>
            <div className='fp-story-info'>
              <h2>{state.selectedStory.title}</h2>
              <p>{state.selectedStory.description}</p>
            </div>
          </dialog>
        </div>
      )}

      {notifOpen && (
        <Modal
          className='fp-profile-modal'
          label={t('РЈРІРµРґРѕРјР»РµРЅРёСЏ', 'Notifications')}
          onClose={() => setNotifOpen(false)}
        >
          <section className='fp-profile-box'>
            <div className='between'>
              <div>
                <div className='eyebrow'>
                  {t('РЈР’Р•Р”РћРњР›Р•РќРРЇ', 'NOTIFICATIONS')}
                </div>
                <h3>{t('Р—Р°СЏРІРєРё РІ РґСЂСѓР·СЊСЏ', 'Friend requests')}</h3>
              </div>
              <button
                type='button'
                className='icon'
                aria-label={t('Р—Р°РєСЂС‹С‚СЊ', 'Close')}
                onClick={() => setNotifOpen(false)}
              >
                Г—
              </button>
            </div>
            {friendRequests.length === 0 ? (
              <p className='muted'>
                {t('РќРѕРІС‹С… СѓРІРµРґРѕРјР»РµРЅРёР№ РЅРµС‚', 'No new notifications')}
              </p>
            ) : (
              friendRequests.map((req) => (
                <FriendRequestRow
                  key={req.id}
                  req={req}
                  t={t}
                  onRespond={respondFriendRequest}
                />
              ))
            )}
          </section>
        </Modal>
      )}
    </section>
  );
}
