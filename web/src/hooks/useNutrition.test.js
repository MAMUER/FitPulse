import { act, renderHook } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import * as api from '../services/api';
import { useNutrition } from './useNutrition';

vi.mock('../services/api', () => ({
  loadMeals: vi.fn(),
  createMeal: vi.fn(),
  removeMeal: vi.fn(),
  updateMeal: vi.fn(),
  loadDishes: vi.fn(),
  addDish: vi.fn(),
}));

function makeState(overrides = {}) {
  return {
    meals: {
      breakfast: { time: '08:00' },
      lunch: { time: '13:00' },
    },
    mealsList: [],
    calendarEvents: {},
    ...overrides,
  };
}

let state;
let update;
let notify;
let result;

function setup(overrides = {}) {
  state = makeState(overrides);
  update = vi.fn();
  notify = vi.fn();
  result = renderHook(() =>
    useNutrition({ state, update, notify })
  ).result;
}

beforeEach(() => {
  vi.clearAllMocks();
});

describe('useNutrition', () => {
  it('returns all nutrition callbacks', () => {
    setup();
    expect(Object.keys(result.current).sort()).toEqual([
      'addDishToCatalog',
      'createMeal',
      'loadDishes',
      'loadMeals',
      'openMeal',
      'removeMeal',
      'saveNutritionGoals',
      'selectMeal',
      'setNutritionPeriod',
      'setTrainingPeriod',
      'toggleMealEaten',
      'updateMeal',
    ]);
  });

  it('loads meals into app state', async () => {
    setup();
    const meals = [{ id: 1, name: 'Овсянка' }];
    api.loadMeals.mockResolvedValue(meals);

    await act(async () => result.current.loadMeals());

    expect(update).toHaveBeenCalledWith({ mealsList: meals });
  });

  it('loadMeals accepts the { meals } payload', async () => {
    setup();
    api.loadMeals.mockResolvedValue({ status: 'ok', meals: [{ id: 2 }] });
    await act(async () => {
      await result.current.loadMeals();
    });
    expect(update).toHaveBeenCalledWith({ mealsList: [{ id: 2 }] });
  });

  it('loadMeals ignores payloads without a list', async () => {
    setup();
    api.loadMeals.mockResolvedValue({ status: 'ok' });
    await act(async () => {
      await result.current.loadMeals();
    });
    expect(update).not.toHaveBeenCalled();
  });

  it('does not request meals for guests', async () => {
    setup({ guest: true });

    await act(async () => result.current.loadMeals());

    expect(api.loadMeals).not.toHaveBeenCalled();
    expect(update).toHaveBeenCalledWith({ mealsList: [] });
  });

  it('loadMeals reports a load failure', async () => {
    setup();
    api.loadMeals.mockRejectedValueOnce(new Error('network down'));
    await act(async () => {
      await result.current.loadMeals();
    });
    expect(notify).toHaveBeenCalledWith('Ошибка загрузки блюд');
  });

  it('creates a meal object and refreshes the list', async () => {
    setup();
    api.createMeal.mockResolvedValue({ id: 1 });
    api.loadMeals.mockResolvedValue({ meals: [] });
    const meal = {
      name: 'Овсянка',
      calories: 360,
      time: '08:00',
      grams: 250,
      meal_slot: 'breakfast',
    };
    let ok = false;
    await act(async () => {
      ok = await result.current.createMeal(meal);
    });
    expect(ok).toBe(true);
    expect(api.createMeal).toHaveBeenCalledWith(meal);
    expect(api.loadMeals).toHaveBeenCalledTimes(1);
  });

  it('createMeal supports the legacy positional signature', async () => {
    setup();
    api.createMeal.mockResolvedValue({ id: 1 });
    api.loadMeals.mockResolvedValue({ meals: [] });
    await act(async () => {
      await result.current.createMeal('Овсянка', 360, '08:00');
    });
    expect(api.createMeal).toHaveBeenCalledWith({
      name: 'Овсянка',
      calories: 360,
      time: '08:00',
    });
  });

  it('createMeal rejects blank and profane names and guests', async () => {
    setup();
    let ok = true;
    await act(async () => {
      ok = await result.current.createMeal({ name: '   ' });
    });
    expect(ok).toBe(false);
    expect(notify).toHaveBeenCalledWith('Введите название блюда');

    notify.mockClear();
    await act(async () => {
      ok = await result.current.createMeal({ name: 'Блядский суп' });
    });
    expect(ok).toBe(false);
    expect(notify).toHaveBeenCalledWith(
      'Название содержит недопустимые слова'
    );
    expect(api.createMeal).not.toHaveBeenCalled();

    setup({ guest: true });
    await act(async () => {
      ok = await result.current.createMeal({ name: 'Суп' });
    });
    expect(ok).toBe(false);
    expect(notify).toHaveBeenCalledWith('Войдите, чтобы добавлять блюда');
  });

  it('createMeal returns false and reports a failure', async () => {
    setup();
    api.createMeal.mockRejectedValueOnce(new Error('write failed'));
    let ok;
    await act(async () => {
      ok = await result.current.createMeal({ name: 'Рис', calories: 300 });
    });
    expect(ok).toBe(false);
    expect(notify).toHaveBeenCalledWith('Ошибка добавления блюда');
  });

  it('removes meals and refreshes the list', async () => {
    setup();
    api.removeMeal.mockResolvedValue({ removed: true });
    api.loadMeals.mockResolvedValue([]);
    let ok = false;
    await act(async () => {
      ok = await result.current.removeMeal(1);
    });
    expect(ok).toBe(true);
    expect(api.removeMeal).toHaveBeenCalledWith(1);
    expect(api.loadMeals).toHaveBeenCalledTimes(1);
  });

  it('removeMeal returns false and reports a failure', async () => {
    setup();
    api.removeMeal.mockRejectedValueOnce(new Error('delete failed'));
    let ok;
    await act(async () => {
      ok = await result.current.removeMeal(1);
    });
    expect(ok).toBe(false);
    expect(notify).toHaveBeenCalledWith('Ошибка удаления блюда');
  });

  it('updateMeal notifies and refreshes on success', async () => {
    setup();
    api.updateMeal.mockResolvedValue({});
    api.loadMeals.mockResolvedValue({ meals: [] });
    let ok = false;
    await act(async () => {
      ok = await result.current.updateMeal('m1', { name: 'Обед' });
    });
    expect(ok).toBe(true);
    expect(api.updateMeal).toHaveBeenCalledWith('m1', { name: 'Обед' });
    expect(notify).toHaveBeenCalledWith('Запись обновлена');
  });

  it('updateMeal reports failures', async () => {
    setup();
    api.updateMeal.mockRejectedValue(new Error('offline'));
    let ok = true;
    await act(async () => {
      ok = await result.current.updateMeal('m1', { name: 'Обед' });
    });
    expect(ok).toBe(false);
    expect(notify).toHaveBeenCalledWith('Ошибка обновления записи');
  });

  it('toggleMealEaten flips the flag and refreshes', async () => {
    const meal = {
      id: 'm1',
      name: 'Омлет',
      calories: 350,
      time: '08:00',
      grams: 150,
      meal_slot: 'breakfast',
      eaten: false,
      dish_id: 2,
    };
    setup({ mealsList: [meal] });
    api.updateMeal.mockResolvedValue({ status: 'ok' });
    api.loadMeals.mockResolvedValue({ meals: [] });
    let ok = false;
    await act(async () => {
      ok = await result.current.toggleMealEaten(meal);
    });
    expect(ok).toBe(true);
    expect(api.updateMeal).toHaveBeenCalledWith('m1', {
      ...meal,
      eaten: true,
    });
    expect(api.loadMeals).toHaveBeenCalled();
  });

  it('toggleMealEaten unmarks an eaten dish', async () => {
    const meal = { id: 'm2', name: 'Яблоко', eaten: true };
    setup({ mealsList: [meal] });
    api.updateMeal.mockResolvedValue({ status: 'ok' });
    api.loadMeals.mockResolvedValue({ meals: [] });
    await act(async () => {
      await result.current.toggleMealEaten(meal);
    });
    expect(api.updateMeal).toHaveBeenCalledWith('m2', {
      id: 'm2',
      name: 'Яблоко',
      eaten: false,
    });
  });

  it('toggleMealEaten returns false without id and reports failures', async () => {
    setup();
    let ok = true;
    await act(async () => {
      ok = await result.current.toggleMealEaten({});
    });
    expect(ok).toBe(false);

    api.updateMeal.mockRejectedValue(new Error('offline'));
    await act(async () => {
      ok = await result.current.toggleMealEaten({ id: 'm1', eaten: false });
    });
    expect(ok).toBe(false);
    expect(notify).toHaveBeenCalledWith('Ошибка обновления записи');
  });

  it('selectMeal scales dish calories to the portion and creates a meal', async () => {
    setup();
    api.createMeal.mockResolvedValue({ status: 'success' });
    api.loadMeals.mockResolvedValue({ meals: [] });
    const dish = {
      id: 2,
      name: 'Омлет',
      kcal: 350,
    };
    let ok = false;
    await act(async () => {
      ok = await result.current.selectMeal('lunch', dish, 200);
    });
    expect(ok).toBe(true);
    expect(api.createMeal).toHaveBeenCalledWith({
      name: 'Омлет',
      calories: 700,
      time: '13:00',
      grams: 200,
      meal_slot: 'lunch',
      eaten: false,
      dish_id: 2,
    });
    expect(api.updateMeal).not.toHaveBeenCalled();
    expect(api.loadMeals).toHaveBeenCalled();
    expect(update).toHaveBeenCalledWith({ selectedMeal: null });
    expect(notify).toHaveBeenCalledWith('Блюдо добавлено в меню');
  });

  it('selectMeal defaults to 100 g and catalog time fallback', async () => {
    setup();
    api.createMeal.mockResolvedValue({});
    api.loadMeals.mockResolvedValue({ meals: [] });
    await act(async () => {
      await result.current.selectMeal(
        'dinner',
        { name: 'Треска', kcal: 430 },
        ''
      );
    });
    expect(api.createMeal).toHaveBeenCalledWith({
      name: 'Треска',
      calories: 430,
      time: '19:00',
      grams: 100,
      meal_slot: 'dinner',
      eaten: false,
      dish_id: null,
    });
  });

  it('selectMeal replaces an existing slot entry when requested', async () => {
    const existing = {
      id: 'm1',
      name: 'Овсянка',
      time: '09:15',
      eaten: true,
      meal_slot: 'breakfast',
    };
    setup({ mealsList: [existing] });
    api.updateMeal.mockResolvedValue({ status: 'ok' });
    api.loadMeals.mockResolvedValue({ meals: [] });
    let ok = false;
    await act(async () => {
      ok = await result.current.selectMeal(
        'breakfast',
        {
          id: 5,
          name: 'Сырники',
          kcal: 400,
        },
        150,
        'm1'
      );
    });
    expect(ok).toBe(true);
    expect(api.updateMeal).toHaveBeenCalledWith('m1', {
      name: 'Сырники',
      calories: 600,
      time: '09:15',
      grams: 150,
      meal_slot: 'breakfast',
      eaten: true,
      dish_id: 5,
    });
    expect(api.createMeal).not.toHaveBeenCalled();
    expect(notify).toHaveBeenCalledWith('Блюдо заменено');
  });

  it('selectMeal rejects guests, empty names, profanity and reports failures', async () => {
    setup();
    let ok = true;
    await act(async () => {
      ok = await result.current.selectMeal('lunch', { name: '  ' }, 100);
    });
    expect(ok).toBe(false);
    expect(notify).toHaveBeenCalledWith('Введите название блюда');

    notify.mockClear();
    await act(async () => {
      ok = await result.current.selectMeal('lunch', { name: 'Fuck salad' }, 100);
    });
    expect(ok).toBe(false);
    expect(notify).toHaveBeenCalledWith(
      'Название содержит недопустимые слова'
    );
    expect(api.createMeal).not.toHaveBeenCalled();

    setup({ guest: true });
    await act(async () => {
      ok = await result.current.selectMeal('lunch', { name: 'Салат' }, 100);
    });
    expect(ok).toBe(false);
    expect(notify).toHaveBeenCalledWith('Войдите, чтобы добавлять блюда');

    setup();
    api.createMeal.mockRejectedValue(new Error('offline'));
    await act(async () => {
      ok = await result.current.selectMeal('lunch', { name: 'Салат' }, 100);
    });
    expect(ok).toBe(false);
    expect(notify).toHaveBeenCalledWith('Ошибка добавления блюда');
  });

  it('selectMeal reports replace failures separately', async () => {
    setup({ mealsList: [{ id: 'm1', meal_slot: 'lunch' }] });
    api.updateMeal.mockRejectedValue(new Error('offline'));
    let ok = true;
    await act(async () => {
      ok = await result.current.selectMeal('lunch', { name: 'Салат' }, 100, 'm1');
    });
    expect(ok).toBe(false);
    expect(notify).toHaveBeenCalledWith('Ошибка замены блюда');
  });

  it('setNutritionPeriod updates period', () => {
    setup();
    result.current.setNutritionPeriod('week');
    expect(update).toHaveBeenCalledWith({ nutritionPeriod: 'week' });
  });

  it('setTrainingPeriod updates period', () => {
    setup();
    result.current.setTrainingPeriod('month');
    expect(update).toHaveBeenCalledWith({ trainingPeriod: 'month' });
  });

  it('openMeal selects slot', () => {
    setup();
    result.current.openMeal('lunch');
    expect(update).toHaveBeenCalledWith({ selectedMeal: 'lunch' });
  });

  it('loadDishes clears the catalog for guests', async () => {
    setup({ guest: true });
    await act(async () => {
      await result.current.loadDishes('breakfast', 'овс');
    });
    expect(update).toHaveBeenCalledWith({ dishes: [] });
    expect(api.loadDishes).not.toHaveBeenCalled();
  });

  it('loadDishes stores the catalog', async () => {
    setup();
    api.loadDishes.mockResolvedValue({ dishes: [{ id: 'd1' }] });
    await act(async () => {
      await result.current.loadDishes('breakfast', 'овс');
    });
    expect(api.loadDishes).toHaveBeenCalledWith('breakfast', 'овс');
    expect(update).toHaveBeenCalledWith({ dishes: [{ id: 'd1' }] });
  });

  it('loadDishes ignores errors and payloads without dishes', async () => {
    setup();
    api.loadDishes.mockResolvedValue({});
    await act(async () => {
      await result.current.loadDishes();
    });
    expect(update).not.toHaveBeenCalled();

    api.loadDishes.mockRejectedValue(new Error('offline'));
    await act(async () => {
      await result.current.loadDishes();
    });
    expect(update).not.toHaveBeenCalled();
  });

  it('addDishToCatalog refuses for guests', async () => {
    setup({ guest: true });
    let ok = true;
    await act(async () => {
      ok = await result.current.addDishToCatalog({ name: 'Борщ' });
    });
    expect(ok).toBe(false);
    expect(notify).toHaveBeenCalledWith('Войдите, чтобы добавлять свои блюда');
    expect(api.addDish).not.toHaveBeenCalled();
  });

  it('addDishToCatalog validates name and profanity', async () => {
    setup();
    let ok = true;
    await act(async () => {
      ok = await result.current.addDishToCatalog({ name: '  ' });
    });
    expect(ok).toBe(false);
    expect(notify).toHaveBeenCalledWith('Введите название блюда');

    notify.mockClear();
    await act(async () => {
      ok = await result.current.addDishToCatalog({ name: 'Блядский суп' });
    });
    expect(ok).toBe(false);
    expect(notify).toHaveBeenCalledWith(
      'Название содержит недопустимые слова'
    );
    expect(api.addDish).not.toHaveBeenCalled();
  });

  it('addDishToCatalog adds and refreshes', async () => {
    setup();
    api.addDish.mockResolvedValue({ status: 'ok', id: 10 });
    api.loadDishes.mockResolvedValue({ dishes: [{ id: 10, name: 'Борщ' }] });
    let ok = false;
    await act(async () => {
      ok = await result.current.addDishToCatalog({ name: ' Борщ ' });
    });
    expect(ok).toBe(true);
    expect(api.addDish).toHaveBeenCalledWith({ name: 'Борщ' });
    expect(api.loadDishes).toHaveBeenCalled();
    expect(notify).toHaveBeenCalledWith('Блюдо добавлено в ваш каталог');
  });

  it('addDishToCatalog reports failures', async () => {
    setup();
    api.addDish.mockRejectedValue(new Error('offline'));
    let ok = true;
    await act(async () => {
      ok = await result.current.addDishToCatalog({ name: 'Борщ' });
    });
    expect(ok).toBe(false);
    expect(notify).toHaveBeenCalledWith('Ошибка добавления блюда');
  });

  it('saveNutritionGoals stores goals and notifies', () => {
    setup();
    act(() => {
      result.current.saveNutritionGoals({ kcal: 2000 });
    });
    expect(update).toHaveBeenCalledWith({ nutritionGoals: { kcal: 2000 } });
    expect(notify).toHaveBeenCalledWith('Цели питания сохранены');
  });
});
