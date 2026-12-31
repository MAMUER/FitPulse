import { useEffect } from 'react';
import { useApp } from '../contexts/AppContext';
import ButtonGroup from '../components/ButtonGroup';
import { QUESTIONS } from '../data/surveyQuestions';

function dotState(index, step) {
  if (index < step) return 'done';
  if (index === step) return 'active';
  return '';
}

function computeDefaultGoal(state) {
  const profile = state.profile || {};
  const survey = state.survey || {};
  const existing = survey.goals;
  if (existing) return existing;

  const age = profile.age || 0;
  const weight = profile.weight_kg || 0;
  const height = profile.height_cm || 0;
  const activity = survey.activity || '';

  const bmi = weight > 0 && height > 0 ? weight / (height / 100) ** 2 : null;

  if (bmi && bmi >= 30) return 'Похудеть';
  if (age >= 60) return 'Улучшить здоровье';
  if (activity === 'Сидячий') return 'Поддерживать форму';
  return 'Похудеть';
}

export default function Survey() {
  const { state, t, go, surveySelect, surveyNext, surveyPrev, deferSurvey } =
    useApp();
  const step = state.survey?.step || 0;
  const question = QUESTIONS[step];

  useEffect(() => {
    if (!question) go('home');
  }, [question, go]);

  if (!question) {
    return null;
  }

  const prevQuestion = QUESTIONS[step - 1];
  const showSectionHeader =
    question?.section &&
    (!prevQuestion || prevQuestion?.section !== question.section);

  const selected = state.survey?.[question.key] || (question.multi ? [] : '');
  const defaultGoal =
    question.key === 'goals' && !selected ? computeDefaultGoal(state) : null;

  const handleNext = async () => {
    const complete = Array.isArray(selected)
      ? selected.length > 0
      : Boolean(selected);
    if (!complete) {
      await surveyNext();
      return;
    }
    await surveyNext();
    if (step === QUESTIONS.length - 1) go('home');
  };

  const handleDefer = () => {
    deferSurvey();
    go('home');
  };

  const completed = step + 1;
  const total = QUESTIONS.length;
  const pct = Math.round((completed / total) * 100);

  return (
    <section className='auth survey'>
      <div className='auth-brand'>
        <h1>{t('Персонализированный опрос', 'Personalized survey')}</h1>
        <p>
          {t(
            'Расскажи о себе, чтобы я мог подобрать идеальную программу',
            'Tell me about yourself so I can choose the perfect program'
          )}
        </p>
        <div className='survey-progress'>
          <div className='survey-progress-bar'>
            <div
              className='survey-progress-fill'
              style={{ width: `${pct}%` }}
            />
          </div>
          <span className='survey-progress-text'>
            {completed} / {total}
          </span>
        </div>
        {showSectionHeader && (
          <div className='survey-section'>
            <span className='survey-section-badge'>
              {question.section?.[0]}
            </span>
            <span className='survey-section-title'>
              {t(...question.section)}
            </span>
          </div>
        )}
      </div>
      <div className='survey-progress-dots'>
        {QUESTIONS.map((item, index) => (
          <div key={item.key} className={`dot ${dotState(index, step)}`} />
        ))}
      </div>
      <h3>{t(...question.title)}</h3>
      <p className='muted'>
        {question.multi
          ? t('Выберите все подходящие варианты', 'Select all that apply')
          : t('Выберите один вариант', 'Select one option')}
      </p>
      <div className='survey-options'>
        {question.options.map(([ru, en]) => {
          const value = question.multi
            ? selected.includes(ru)
            : selected === ru;
          const isDefault =
            question.key === 'goals' && !selected.length && defaultGoal === ru;
          return (
            <label key={ru}>
              <input
                type={question.multi ? 'checkbox' : 'radio'}
                name={`survey_${question.key}`}
                value={ru}
                checked={value || isDefault}
                defaultChecked={isDefault}
                onChange={() => surveySelect(question.key, ru, question.multi)}
              />
              {t(ru, en)}
            </label>
          );
        })}
      </div>
      <div className='form-row' style={{ marginTop: 20 }}>
        <ButtonGroup className='survey-nav'>
          {step > 0 && (
            <button type='button' className='secondary' onClick={surveyPrev}>
              {t('Назад', 'Back')}
            </button>
          )}
          <button type='button' className='primary full' onClick={handleNext}>
            {step < QUESTIONS.length - 1
              ? t('Далее', 'Next')
              : t('Завершить', 'Complete')}
          </button>
          <button type='button' className='secondary full' onClick={handleDefer}>
            {t('Заполнить позже', 'Complete later')}
          </button>
        </ButtonGroup>
      </div>
    </section>
  );
}
