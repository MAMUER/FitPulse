import { useCallback } from 'react';
import * as api from '../services/api';
import { t } from '../utils/i18n';

const EXCLUSIVE = new Set([
  'Нет аллергий',
  'Нет ограничений',
  'No allergies',
  'No restrictions',
  'Нет инвентаря',
  'None',
]);

const OPTIONAL_KEYS = new Set([
  'hardeningLevel',
  'hardeningStartTemp',
  'morningExerciseDuration',
  'morningExerciseFocus',
  'foodPreferences',
]);

export function useSurvey({ state, update, notify }) {
  const surveySelect = useCallback(
    (key, value, isMulti) => {
      const survey = { ...state.survey };
      if (isMulti) {
        const arr = [...(survey[key] || [])];
        const idx = arr.indexOf(value);
        if (idx > -1) {
          arr.splice(idx, 1);
        } else if (EXCLUSIVE.has(value)) {
          arr.length = 0;
          arr.push(value);
        } else {
          const exIdx = arr.findIndex((v) => EXCLUSIVE.has(v));
          if (exIdx > -1) arr.splice(exIdx, 1);
          arr.push(value);
        }
        survey[key] = arr;
      } else {
        survey[key] = value;
      }
      update({ survey, surveyDeferred: false });
    },
    [state.survey, update]
  );

  const saveSurveyToBackend = useCallback(async (survey) => {
    try {
      await api.saveSurvey({ survey, survey_completed: true });
    } catch {
    }
  }, []);

  const loadSurveyFromBackend = useCallback(async () => {
    try {
      const data = await api.loadSurvey();
      if (data?.survey) {
        update({ survey: data.survey, surveyCompleted: data.survey_completed });
      }
    } catch {
    }
  }, [update]);

  const surveyNext = useCallback(async () => {
    const steps = [
      'allergies',
      'restrictions',
      'goals',
      'activity',
      'diet',
      'foodBudget',
      'foodPreferences',
      'sleepHours',
      'waterIntake',
      'trainingLocation',
      'equipmentInventory',
      'preferredWorkouts',
      'trainingDays',
      'trainingHoursPerDay',
      'hardeningEnabled',
      'hardeningLevel',
      'hardeningStartTemp',
      'morningExerciseEnabled',
      'morningExerciseDuration',
      'morningExerciseFocus',
      'programType',
    ];
    const key = steps[state.survey.step];
    const val = state.survey[key];
    const isOptional = OPTIONAL_KEYS.has(key);

    if (Array.isArray(val) && val.length === 0 && !isOptional) {
      notify(t('Выберите хотя бы один вариант', 'Select at least one option'));
      return;
    }
    if (typeof val === 'string' && !val && !isOptional) {
      notify(t('Выберите один вариант', 'Select one option'));
      return;
    }
    if (state.survey.step < steps.length - 1) {
      update({ survey: { ...state.survey, step: state.survey.step + 1 } });
    } else {
      update({ surveyCompleted: true, surveyDeferred: false, screen: 'home' });
      await saveSurveyToBackend(state.survey);
    }
  }, [state.survey, update, notify, saveSurveyToBackend]);

  const surveyPrev = useCallback(() => {
    if (state.survey.step > 0) {
      update({ survey: { ...state.survey, step: state.survey.step - 1 } });
    }
  }, [state.survey, update]);

  const deferSurvey = useCallback(() => {
    update({ surveyDeferred: true, screen: 'home' });
  }, [update]);

  const resumeSurvey = useCallback(() => {
    update({ screen: 'survey', surveyDeferred: false });
  }, [update]);

  return {
    surveySelect,
    surveyNext,
    surveyPrev,
    deferSurvey,
    resumeSurvey,
    loadSurveyFromBackend,
  };
}
