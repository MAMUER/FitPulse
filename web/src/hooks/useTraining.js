import { useCallback } from 'react';
import * as api from '../services/api';

export function useTraining({ state, update, notify }) {
  const setTrainingPeriod = useCallback(
    (period) => {
      update({ trainingPeriod: period });
    },
    [update]
  );

  const toggleWorkout = useCallback(
    (id) => {
      update({ selectedWorkout: state.selectedWorkout === id ? null : id });
    },
    [state.selectedWorkout, update]
  );

  const startWorkout = useCallback(
    async (title) => {
      const completed = state.completedWorkouts || [];
      if (completed.includes(title)) {
        notify('Эта тренировка уже отмечена как выполненная');
        return;
      }
      try {
        await api.completeWorkout('default', title, 5, 'Completed');
        const newCompleted = [...completed, title];
        const newDaily = (state.dailyCompleted || 0) + 1;
        const td = state.trainingData?.day;
        const newTrainingData = td
          ? {
              ...td,
              completed: Math.min(td.goal || 3, (td.completed || 0) + 1),
              minutes: (td.minutes || 0) + 42,
              calories: (td.calories || 0) + 420,
            }
          : td;
        update({
          completedWorkouts: newCompleted,
          dailyCompleted: newDaily,
          points: (state.points || 0) + 40,
          xp: (state.xp || 0) + 40,
          trainingMinutes: (state.trainingMinutes || 0) + 42,
          caloriesBurned: (state.caloriesBurned || 0) + 420,
          trainingData: newTrainingData
            ? { ...state.trainingData, day: newTrainingData }
            : state.trainingData,
        });
        notify(`${title}\n✓ Тренировка завершена. +40 XP`);
      } catch {
        notify('Ошибка завершения тренировки');
      }
    },
    [
      state.completedWorkouts,
      state.dailyCompleted,
      state.points,
      state.xp,
      state.trainingMinutes,
      state.caloriesBurned,
      state.trainingData,
      update,
      notify,
    ]
  );

  const loadTrainingPlans = useCallback(async () => {
    try {
      const data = await api.loadTrainingPlans();
      if (Array.isArray(data?.plans)) {
        update({ trainingPlans: data.plans });
      }
    } catch {}
  }, [update]);

  const loadAchievements = useCallback(async () => {
    if (state.guest) return;

    try {
      const achievements = await api.loadAchievements();
      if (Array.isArray(achievements)) {
        update({ achievementsBackend: achievements });
      }
    } catch {
      notify('Ошибка загрузки достижений');
    }
  }, [state.guest, update, notify]);

  const generatePlan = useCallback(
    async (params = {}) => {
      try {
        const data = await api.generatePlan(params);
        if (data) {
          await loadTrainingPlans();
          notify('План создан');
          return data;
        }
      } catch {
        notify('Ошибка генерации плана');
      }
      return null;
    },
    [loadTrainingPlans, notify]
  );

  const getPlanDetails = useCallback(
    async (planId) => {
      try {
        const data = await api.getPlanDetails(planId);
        return data;
      } catch {
        notify('Ошибка загрузки плана');
        return null;
      }
    },
    [notify]
  );

  const loadProgress = useCallback(async () => {
    try {
      await api.loadProgress();
    } catch {}
  }, []);

  const loadPlanStatus = useCallback(async () => {
    try {
      const data = await api.loadPlanStatus();
      if (data?.plan_status) {
        update({
          planStatus: data.plan_status,
          planId: data.plan_id || null,
          planNextUpdate: data.next_update || null,
          planCanUpdate: Boolean(data.can_update),
        });
      } else {
        update({
          planStatus: null,
          planId: null,
          planNextUpdate: null,
          planCanUpdate: false,
        });
      }
    } catch {
      update({
        planStatus: null,
        planId: null,
        planNextUpdate: null,
        planCanUpdate: false,
      });
    }
  }, [update]);

  const requestPlanUpdate = useCallback(async () => {
    if (!state.planCanUpdate) return null;
    try {
      const data = await api.requestPlanUpdate();
      if (data) {
        await loadPlanStatus();
        notify('План обновлён');
        return data;
      }
    } catch {
      notify('Ошибка обновления плана');
    }
    return null;
  }, [state.planCanUpdate, loadPlanStatus, notify]);

  const loadMealSlots = useCallback(async () => {
    try {
      const data = await api.loadMealSlots();
      if (data && Array.isArray(data.slots)) {
        update({ mealSlots: data.slots });
      }
    } catch {
      notify('Ошибка загрузки приёмов пищи');
    }
  }, [update, notify]);

  const createMealSlot = useCallback(
    async ({ slotName, slotTime, isActive } = {}) => {
      try {
        const data = await api.createMealSlot({ slotName, slotTime, isActive });
        if (data && data.slot_id) {
          notify(t('Приём пищи создан', 'Meal slot created'));
          await loadMealSlots();
          return data.slot_id;
        }
      } catch {
        notify('Ошибка создания приёма пищи');
      }
      return null;
    },
    [loadMealSlots, notify]
  );

  const loadWaterIntake = useCallback(
    async (date) => {
      try {
        const data = await api.getWaterIntake(date);
        if (data) {
          update({
            waterIntake: Number(data.glasses || 0),
            waterGoal: Number(data.goal || 8),
            waterDate: data.date || date,
          });
        }
      } catch {
        notify('Ошибка загрузки нормы воды');
      }
    },
    [update, notify]
  );

  const setWaterIntake = useCallback(
    async (glasses) => {
      const date = state.waterDate || new Date().toISOString().slice(0, 10);
      const prevIntake = state.waterIntake || 0;
      const prevGoal = state.waterGoal || 8;
      update({ waterIntake: glasses, lastWaterUpdate: Date.now() });
      try {
        await api.setWaterIntake(date, glasses);
        notify('Объём воды обновлён');
      } catch {
        update({ waterIntake: prevIntake, waterGoal: prevGoal });
        notify('Ошибка обновления объёма воды');
      }
    },
    [state.waterIntake, state.waterGoal, state.waterDate, update, notify]
  );

  const completeWorkout = useCallback(
    async (planId, workoutId, rating = 5, feedback = '') => {
      try {
        await api.completeWorkout(planId, workoutId, rating, feedback);
      } catch {
        notify('Ошибка завершения тренировки');
      }
    },
    [notify]
  );

  return {
    setTrainingPeriod,
    toggleWorkout,
    startWorkout,
    loadTrainingPlans,
    loadAchievements,
    generatePlan,
    getPlanDetails,
    loadProgress,
    loadPlanStatus,
    requestPlanUpdate,
    loadMealSlots,
    loadWaterIntake,
    setWaterIntake,
    createMealSlot,
    completeWorkout,
  };
}
