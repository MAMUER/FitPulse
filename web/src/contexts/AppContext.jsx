import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
} from 'react';
import { useAI } from '../hooks/useAI';
import { useAuth } from '../hooks/useAuth';
import { useCalendar } from '../hooks/useCalendar';
import { useHealth } from '../hooks/useHealth';
import { useNavigation } from '../hooks/useNavigation';
import { useNutrition } from '../hooks/useNutrition';
import { useProfile } from '../hooks/useProfile';
import { useSettings } from '../hooks/useSettings';
import { useStories } from '../hooks/useStories';
import { useSurvey } from '../hooks/useSurvey';
import { useTraining } from '../hooks/useTraining';
import { useUI } from '../hooks/useUI';
import { getInitialState } from '../reducers/appState';
import { saveState } from '../services/storage';
import { formatRelativeDate, safeText } from '../utils/helpers';
import { getMonthName, setLanguage, t } from '../utils/i18n';

const AppContext = createContext(null);

export function resolvePathname(win = globalThis.window) {
  if (!win) return '';
  return win.location?.pathname || '';
}

export function AppProvider({ children }) {
  const [state, setState] = useState(() => getInitialState());
  const toastTimer = useRef(null);
  const sessionCleared = useRef(false);

  const update = useCallback((updates) => {
    setState((prev) => {
      if (typeof updates === 'function') {
        updates = updates(prev);
      }
      return { ...prev, ...updates };
    });
  }, []);

  const notify = useCallback(
    (message, duration = 2600) => {
      update({ __toast: message, __toastTimer: Date.now() });
      if (toastTimer.current) {
        clearTimeout(toastTimer.current);
      }
      toastTimer.current = setTimeout(
        () => update({ __toast: null }),
        duration
      );
    },
    [update]
  );

  useEffect(
    () => () => {
      if (toastTimer.current) {
        clearTimeout(toastTimer.current);
      }
    },
    []
  );

  const save = useCallback(() => {
    if (state.authenticated) {
      sessionCleared.current = false;
    } else if (sessionCleared.current) {
      return;
    }
    try {
      saveState({
        screen: state.screen,
        theme: state.theme,
        highContrast: state.highContrast,
        language: state.language,
        profileImage: state.profileImage,
        profileName: state.profile.name,
        email: state.profile.email,
        phone: state.profile.phone,
        twoFactor: state.profile.twoFactor,
        assistantStyle: state.profile.assistantStyle,
        devices: state.profile.devices,
        bio: state.profile.bio,
        status: state.profile.status,
        friendsCount: state.profile.friends,
        calendarEvents: state.calendarEvents,
        weightHistory: state.weightHistory,
        customExercises: state.customExercises,
        customMeals: state.customMeals,
        waterIntake: state.waterIntake,
        waterDate: state.waterDate,
        points: state.points,
        level: state.level,
        streak: state.streak,
        maxStreak: state.maxStreak,
        friends: state.friends,
        hackIndex: state.hackIndex,
        nutritionPeriod: state.nutritionPeriod,
        trainingPeriod: state.trainingPeriod,
        calendarMonthIndex: state.calendarMonthIndex,
        calendarYear: state.calendarYear,
        completedWorkouts: state.completedWorkouts,
        dailyCompleted: state.dailyCompleted,
        xp: state.xp,
        trainingMinutes: state.trainingMinutes,
        caloriesBurned: state.caloriesBurned,
        biometrics: state.biometrics,
        bodyComposition: state.bodyComposition,
        trainingPlans: state.trainingPlans,
        selectedPlanId: state.selectedPlanId,
        mealsList: state.mealsList,
        calendarEventsList: state.calendarEventsList,
        achievementsBackend: state.achievementsBackend,
        conditions: state.conditions,
        aiClassification: state.aiClassification,
        aiPlan: state.aiPlan,
        aiDiet: state.aiDiet,
        survey: state.survey,
        surveyCompleted: state.surveyCompleted,
        surveyDeferred: state.surveyDeferred,
        registered: state.registered,
        guest: state.guest,
        region: state.region,
        storySeen: state.storySeen,
      });
    } catch {}
  }, [state]);

  useEffect(() => {
    save();
  }, [save]);

  useEffect(() => {
    document.documentElement.dataset.theme = state.theme;
    document.documentElement.dataset.highcontrast = state.highContrast
      ? 'on'
      : 'off';
    document.documentElement.lang = state.language === 'en' ? 'en' : 'ru';
    setLanguage(state.language === 'en' ? 'en' : 'ru');
  }, [state.theme, state.language, state.highContrast]);

  const handleLogout = useCallback(() => {
    sessionCleared.current = true;
  }, []);

  const auth = useAuth({ state, update, notify, onLogout: handleLogout });
  const navigation = useNavigation({ state, update });
  const ui = useUI({ state, update, notify });
  const calendar = useCalendar({
    state,
    update,
    notify,
    getMonthName,
    language: state.language,
  });
  const nutrition = useNutrition({
    state,
    update,
    notify,
    getMonthName,
    language: state.language,
  });
  const training = useTraining({ state, update, notify });
  const health = useHealth({ state, update, notify, t });
  const profile = useProfile({ state, update, notify });
  const stories = useStories({ state, update });
  const survey = useSurvey({ state, update, notify });
  const ai = useAI({ state, update, notify });
  const settings = useSettings({ state, update, notify });

  useEffect(() => {
    if (state.profileLoaded || state.guest) return;
    void profile.loadProfile();
  }, [state.profileLoaded, state.guest, profile.loadProfile]);

  useEffect(() => {
    if (!state.authenticated) return;
    void health.loadBiometrics();
    void training.loadTrainingPlans();
    void training.loadMealSlots();
    void training.loadPlanStatus();
    void training.loadWaterIntake(new Date().toISOString().slice(0, 10));
    void health.loadConditions();
    void health.loadMenstrualCycles();
    void health.loadBodyComposition();
  }, [
    state.authenticated,
    health.loadBiometrics,
    training.loadTrainingPlans,
    training.loadMealSlots,
    training.loadWaterIntake,
    health.loadConditions,
    health.loadMenstrualCycles,
    health.loadBodyComposition,
  ]);

  const value = useMemo(
    () => ({
      state,
      t,
      getMonthName,
      safeText,
      formatRelativeDate,
      notify,
      update,
      canEdit: state.authenticated !== false,
      ...auth,
      ...navigation,
      ...ui,
      ...calendar,
      ...nutrition,
      ...training,
      ...health,
      ...profile,
      ...stories,
      ...survey,
      ...ai,
      ...settings,
    }),
    [
      state,
      notify,
      update,
      auth,
      navigation,
      ui,
      calendar,
      nutrition,
      training,
      health,
      profile,
      stories,
      survey,
      ai,
      settings,
    ]
  );

  return <AppContext.Provider value={value}>{children}</AppContext.Provider>;
}

export function useApp() {
  const ctx = useContext(AppContext);
  if (!ctx) throw new Error('useApp must be used within AppProvider');
  return ctx;
}
