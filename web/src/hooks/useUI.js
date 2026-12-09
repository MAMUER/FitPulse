import { useCallback } from 'react';
import { setLanguage } from '../utils/i18n';

export function useUI({ state, update, notify }) {
  const toggleTheme = useCallback(() => {
    update({ theme: state.theme === 'dark' ? 'light' : 'dark' });
  }, [state.theme, update]);

  const toggleLanguage = useCallback(() => {
    const next = state.language === 'ru' ? 'en' : 'ru';
    update({ language: next });
    setLanguage(next);
  }, [state.language, update, setLanguage]);

  const toggleHighContrast = useCallback(() => {
    update({ highContrast: !state.highContrast });
  }, [state.highContrast, update]);

  const toggleTwoFactor = useCallback(() => {
    const next = !state.profile.twoFactor;
    if (
      next &&
      !confirm(
        'Включить двухфакторную аутентификацию? Для реальной защиты потребуется серверная проверка второго фактора.'
      )
    )
      return;
    update({ profile: { ...state.profile, twoFactor: next } });
  }, [state.profile, update]);

  const showNotification = useCallback(() => {
    const msgs = [
      '💧 Не забудь выпить стакан воды!',
      '🍽️ Время обеда — 13:20',
      '🏋️ Тренировка в 18:30',
      '😴 Пора готовиться ко сну',
    ];
    notify(msgs.join('\n'));
  }, [notify]);

  const closeMetric = useCallback(() => {
    update({ selectedMetric: null });
  }, [update]);

  const openMetric = useCallback(
    (metric) => {
      update({ selectedMetric: metric });
    },
    [update]
  );

  const closeMeal = useCallback(() => {
    update({ selectedMeal: null });
  }, [update]);

  const closeAchievement = useCallback(() => {
    update({ selectedAchievement: null });
  }, [update]);

  const nextHack = useCallback(() => {
    const total = state.hackList?.length || 1;
    update({ hackIndex: ((state.hackIndex || 0) + 1) % total });
  }, [state.hackIndex, state.hackList, update]);

  return {
    toggleTheme,
    toggleLanguage,
    toggleHighContrast,
    toggleTwoFactor,
    showNotification,
    openMetric,
    closeMetric,
    closeMeal,
    closeAchievement,
    nextHack,
  };
}
