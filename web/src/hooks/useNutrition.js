import { useCallback } from 'react';
import * as api from '../services/api';
import { containsProfanity } from '../utils/profanity';
import { t } from '../utils/i18n';

const SLOT_TIMES = {
  breakfast: '08:00',
  lunch: '13:00',
  snack: '16:30',
  dinner: '19:00',
};

function normalizePortion(grams) {
  const parsed = Number.parseInt(grams, 10);
  if (!Number.isFinite(parsed) || parsed <= 0) return 100;
  return Math.min(parsed, 5000);
}

function normalizeDishId(dish) {
  const raw = dish?.id;
  if (raw === null || raw === undefined || raw === '') return null;
  const id = Number(raw);
  return Number.isInteger(id) && id > 0 ? id : null;
}

function dishPortion(dish, grams) {
  const portion = normalizePortion(grams);
  const ratio = portion / 100;
  return {
    name: String(dish?.name || '').trim(),
    calories: Math.round((Number(dish?.kcal) || 0) * ratio),
    grams: portion,
    dish_id: normalizeDishId(dish),
  };
}

export function useNutrition({ state, update, notify }) {
  const loadMeals = useCallback(async () => {
    if (state.guest) {
      update({ mealsList: [] });
      return;
    }

    try {
      const payload = await api.loadMeals();
      let list = null;
      if (Array.isArray(payload)) {
        list = payload;
      } else if (Array.isArray(payload?.meals)) {
        list = payload.meals;
      }
      if (list) update({ mealsList: list });
    } catch {
      notify('Ошибка загрузки блюд');
    }
  }, [state.guest, update, notify]);

  const createMeal = useCallback(
    async (mealOrName, calories, time) => {
      const meal =
        typeof mealOrName === 'object' && mealOrName !== null
          ? mealOrName
          : { name: mealOrName, calories, time };
      if (state.guest) {
        notify('Войдите, чтобы добавлять блюда');
        return false;
      }
      const name = String(meal.name || '').trim();
      if (!name) {
        notify('Введите название блюда');
        return false;
      }
      if (containsProfanity(name)) {
        notify('Название содержит недопустимые слова');
        return false;
      }
      try {
        await api.createMeal({ ...meal, name });
        await loadMeals();
        return true;
      } catch {
        notify('Ошибка добавления блюда');
        return false;
      }
    },
    [state.guest, loadMeals, notify]
  );

  const removeMeal = useCallback(
    async (mealId) => {
      try {
        await api.removeMeal(mealId);
        await loadMeals();
        return true;
      } catch {
        notify('Ошибка удаления блюда');
        return false;
      }
    },
    [loadMeals, notify]
  );

  const updateMeal = useCallback(
    async (mealId, meal) => {
      try {
        await api.updateMeal(mealId, meal);
        await loadMeals();
        notify('Запись обновлена');
        return true;
      } catch {
        notify('Ошибка обновления записи');
        return false;
      }
    },
    [loadMeals, notify]
  );

  const toggleMealEaten = useCallback(
    async (meal) => {
      if (!meal?.id) return false;
      const stored = (state.mealsList || []).find(
        (item) => String(item.id) === String(meal.id)
      );
      const current = { ...(stored || meal), ...meal };
      const next = { ...current, eaten: !current.eaten };
      try {
        await api.updateMeal(current.id, next);
        await loadMeals();
        return true;
      } catch {
        notify('Ошибка обновления записи');
        return false;
      }
    },
    [state.mealsList, loadMeals, notify]
  );

  const setNutritionPeriod = useCallback(
    (period) => {
      update({ nutritionPeriod: period });
    },
    [update]
  );

  const loadDishes = useCallback(
    async (slot = '', q = '') => {
      if (state.guest) {
        update({ dishes: [] });
        return;
      }
      try {
        const data = await api.loadDishes(slot, q);
        if (data?.dishes) update({ dishes: data.dishes });
      } catch {
      }
    },
    [state.guest, update]
  );

  const addDishToCatalog = useCallback(
    async (dish) => {
      if (state.guest) {
        notify('Войдите, чтобы добавлять свои блюда');
        return false;
      }
      const name = String(dish?.name || '').trim();
      if (!name) {
        notify('Введите название блюда');
        return false;
      }
      if (containsProfanity(name)) {
        notify('Название содержит недопустимые слова');
        return false;
      }
      try {
        await api.addDish({ ...dish, name });
        await loadDishes();
        notify('Блюдо добавлено в ваш каталог');
        return true;
      } catch {
        notify('Ошибка добавления блюда');
        return false;
      }
    },
    [state.guest, loadDishes, notify]
  );

  const saveNutritionGoals = useCallback(
    (goals) => {
      update({ nutritionGoals: goals });
      notify('Цели питания сохранены');
    },
    [update, notify]
  );

  const setTrainingPeriod = useCallback(
    (period) => {
      update({ trainingPeriod: period });
    },
    [update]
  );

  const openMeal = useCallback(
    (slot) => {
      update({ selectedMeal: slot });
    },
    [update]
  );

  const selectMeal = useCallback(
    async (slot, dish, grams = 100, replaceMealId = null) => {
      if (state.guest) {
        notify(t('Войдите, чтобы добавлять блюда', 'Sign in to add dishes'));
        return false;
      }
      const portion = dishPortion(dish, grams);
      if (!portion.name) {
        notify('Введите название блюда');
        return false;
      }
      if (containsProfanity(portion.name)) {
        notify(
          t(
            'Название содержит недопустимые слова',
            'Name contains inappropriate words'
          )
        );
        return false;
      }
      const list = state.mealsList || [];
      const existing = replaceMealId
        ? list.find((item) => String(item.id) === String(replaceMealId))
        : null;
      const payload = {
        name: portion.name,
        calories: portion.calories,
        time: existing?.time || state.meals?.[slot]?.time || SLOT_TIMES[slot] || '',
        grams: portion.grams,
        meal_slot: slot,
        eaten: existing ? Boolean(existing.eaten) : false,
        dish_id: portion.dish_id,
      };
      try {
        if (replaceMealId) {
          await api.updateMeal(replaceMealId, payload);
        } else {
          await api.createMeal(payload);
        }
        await loadMeals();
        update({ selectedMeal: null });
        notify(replaceMealId ? 'Блюдо заменено' : 'Блюдо добавлено в меню');
        return true;
      } catch {
        notify(
          replaceMealId ? 'Ошибка замены блюда' : 'Ошибка добавления блюда'
        );
        return false;
      }
    },
    [state.guest, state.meals, state.mealsList, loadMeals, notify, update]
  );

  return {
    loadMeals,
    loadDishes,
    addDishToCatalog,
    saveNutritionGoals,
    createMeal,
    removeMeal,
    updateMeal,
    toggleMealEaten,
    setNutritionPeriod,
    setTrainingPeriod,
    openMeal,
    selectMeal,
  };
}
