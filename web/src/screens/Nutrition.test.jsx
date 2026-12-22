import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { useApp } from '../contexts/AppContext';
import Nutrition from './Nutrition';

vi.mock('../contexts/AppContext', () => ({
  useApp: vi.fn(),
}));

const meals = {
  breakfast: {
    label: 'Завтрак',
    icon: 'fa-mug-hot',
    time: '08:00',
    title: 'Овсянка',
    kcal: 420,
  },
  lunch: {
    label: 'Обед',
    icon: 'fa-bowl-food',
    time: '13:20',
    title: 'Курица с рисом',
    kcal: 650,
  },
  snack: {
    label: 'Полдник',
    icon: 'fa-apple-whole',
    time: '16:30',
    title: 'Яблоко',
    kcal: 95,
  },
  dinner: {
    label: 'Ужин',
    icon: 'fa-fish',
    time: '19:30',
    title: 'Лосось',
    kcal: 520,
  },
};

const dishes = [
  {
    id: 1,
    name: 'Омлет',
    meal_slot: 'breakfast',
    kcal: 350,
    protein_g: 24,
    fat_g: 22,
    carbs_g: 6,
  },
  {
    id: 2,
    name: 'Индейка',
    meal_slot: 'lunch',
    kcal: 590,
    protein_g: 48,
    fat_g: 12,
    carbs_g: 55,
  },
  {
    id: 3,
    name: 'Треска',
    meal_slot: 'dinner',
    kcal: 430,
    protein_g: 34,
    fat_g: 9,
    carbs_g: 26,
  },
];

const lunchEntry = {
  id: 7,
  name: 'Яйца',
  calories: 200,
  time: '08:00',
  grams: 120,
  meal_slot: 'breakfast',
  eaten: false,
};

function makeContext(overrides = {}) {
  const { state: stateOverrides, t: tOverride, ...rest } = overrides;
  const defaultMealSlots = [
    { ID: 'breakfast', slot_name: 'breakfast', slot_time: '08:00', is_active: true, sort_order: 1 },
    { ID: 'lunch', slot_name: 'lunch', slot_time: '13:00', is_active: true, sort_order: 2 },
    { ID: 'snack', slot_name: 'snack', slot_time: '16:00', is_active: true, sort_order: 3 },
    { ID: 'dinner', slot_name: 'dinner', slot_time: '19:00', is_active: true, sort_order: 4 },
  ];
  return {
    state: {
      language: 'ru',
      meals,
      dishes,
      mealSlots: stateOverrides?.mealSlots ?? defaultMealSlots,
      nutritionGoals: {},
      survey: { goals: ['Поддерживать форму'] },
      nutritionPeriod: 'day',
      nutritionData: {
        day: {
          calories: 1685,
          goal: 2350,
          protein: 124,
          fats: 66,
          carbs: 188,
        },
        week: {
          calories: 11800,
          goal: 16450,
          protein: 860,
          fats: 470,
          carbs: 1320,
        },
        month: {
          calories: 50200,
          goal: 70500,
          protein: 3700,
          fats: 2010,
          carbs: 5650,
        },
      },
      mealsList: [lunchEntry],
      selectedMeal: null,
      planStatus: null,
      planId: null,
      planNextUpdate: null,
      planCanUpdate: false,
      waterIntake: 2,
      waterGoal: 8,
      ...stateOverrides,
    },
    t: tOverride || ((ru, _en) => ru),
    canEdit: true,
    go: vi.fn(),
    notify: vi.fn(),
    loadMeals: vi.fn(),
    loadDishes: vi.fn(),
    loadMealSlots: vi.fn(),
    loadPlanStatus: vi.fn(),
    requestPlanUpdate: vi.fn(),
    loadWaterIntake: vi.fn(),
    openMeal: vi.fn(),
    closeMeal: vi.fn(),
    selectMeal: vi.fn().mockResolvedValue(true),
    setNutritionPeriod: vi.fn(),
    quickAI: vi.fn(),
    removeMeal: vi.fn().mockResolvedValue(true),
    toggleMealEaten: vi.fn().mockResolvedValue(true),
    addDishToCatalog: vi.fn().mockResolvedValue(true),
    saveNutritionGoals: vi.fn(),
    drinkWater: vi.fn(),
    removeWater: vi.fn(),
    ...rest,
  };
}

function renderWith(overrides = {}) {
  const context = makeContext(overrides);
  useApp.mockReturnValue(context);
  render(<Nutrition />);
  return context;
}

function slotArticle(slot) {
  return document.querySelector(`[data-slot="${slot}"]`);
}

describe('Nutrition', () => {
  it('renders the nutrition plan, menu and loads data', () => {
    const context = renderWith();

    expect(context.loadMeals).toHaveBeenCalled();
    expect(context.loadDishes).toHaveBeenCalled();
    expect(context.loadMealSlots).toHaveBeenCalled();
    expect(context.loadWaterIntake).toHaveBeenCalled();
    expect(screen.getByText('План питания')).toBeInTheDocument();
    expect(screen.getByText('1 685')).toBeInTheDocument();
    expect(screen.getByText('Яйца')).toBeInTheDocument();
  });

  it('removes legacy catalog, diary, photo and custom slot sections', () => {
    renderWith();

    expect(screen.queryByText('Каталог блюд')).not.toBeInTheDocument();
    expect(screen.queryByText('Дневник питания')).not.toBeInTheDocument();
    expect(screen.queryByText('Записей пока нет')).not.toBeInTheDocument();
    expect(document.getElementById('mealSearch')).toBeNull();
    expect(document.getElementById('customSlot')).toBeNull();
    expect(document.querySelector('.ai-suggestions')).toBeNull();
    expect(document.querySelector('input[type="file"]')).toBeNull();
    expect(screen.queryByText(/Добавить фото/)).not.toBeInTheDocument();
    expect(screen.queryByText('Приём пищи (необязательно)')).not.toBeInTheDocument();
  });

  it('switches the nutrition period', () => {
    const context = renderWith();
    fireEvent.click(screen.getByRole('button', { name: 'Неделя' }));

    expect(context.setNutritionPeriod).toHaveBeenCalledWith('week');
  });

  it('shows portion grams and calories for menu entries', () => {
    renderWith();

    const entry = screen.getByText('Яйца').closest('.meal-entry');
    expect(within(entry).getByText('120 г')).toBeInTheDocument();
    expect(within(entry).getByText(/200 ккал/)).toBeInTheDocument();
    expect(within(entry).queryByText(/Б \d/)).not.toBeInTheDocument();
    expect(within(entry).getByText(/08:00/)).toBeInTheDocument();
  });

  it('marks an entry as eaten', () => {
    const context = renderWith();
    const button = screen.getByRole('button', { name: 'Отметить съеденным' });
    expect(button).toHaveAttribute('aria-pressed', 'false');

    fireEvent.click(button);

    expect(context.toggleMealEaten).toHaveBeenCalledWith(lunchEntry);
  });

  it('unmarks an eaten entry', () => {
    const eatenEntry = { ...lunchEntry, id: 8, eaten: true };
    const context = renderWith({ state: { mealsList: [eatenEntry] } });
    const button = screen.getByRole('button', { name: 'Снять отметку' });

    expect(button).toHaveAttribute('aria-pressed', 'true');
    expect(slotArticle('breakfast')).toHaveTextContent('1/1 съедено');

    fireEvent.click(button);

    expect(context.toggleMealEaten).toHaveBeenCalledWith(eatenEntry);
  });

  it('deletes an entry from the menu', () => {
    const context = renderWith();
    fireEvent.click(screen.getByLabelText('Удалить'));

    expect(context.removeMeal).toHaveBeenCalledWith(7);
  });

  it('groups entries by meal slot and shows grams', () => {
    renderWith({
      state: {
        mealsList: [
          { id: 20, name: 'Дневной перекус', time: '13:30', grams: 80, meal_slot: 'lunch' },
          { id: 21, name: 'Вечерний ужин', time: '19:00', grams: 200, meal_slot: 'dinner' },
          { id: 22, name: 'Ранний завтрак', time: '07:15', grams: 90, meal_slot: 'breakfast' },
        ],
      },
    });

    expect(within(slotArticle('lunch')).getByText('Дневной перекус')).toBeInTheDocument();
    expect(within(slotArticle('dinner')).getByText('Вечерний ужин')).toBeInTheDocument();
    expect(within(slotArticle('breakfast')).getByText('Ранний завтрак')).toBeInTheDocument();
    expect(within(slotArticle('lunch')).getByText('80 г')).toBeInTheDocument();
  });

  it('renders entries with missing time/grams safely', () => {
    renderWith({
      state: {
        mealsList: [{ id: 23, name: 'Без времени', time: '', grams: 0, meal_slot: 'breakfast' }],
      },
    });
    expect(within(slotArticle('breakfast')).getByText('Без времени')).toBeInTheDocument();
    expect(within(slotArticle('breakfast')).getByText('0 г')).toBeInTheDocument();
  });

  it('shows entry and empty slot state independently', () => {
    renderWith();
    expect(within(slotArticle('breakfast')).getByText('Яйца')).toBeInTheDocument();
    expect(within(slotArticle('lunch')).getByText('не выбрано')).toBeInTheDocument();
  });

  it('opens the meal picker for a slot', () => {
    const context = renderWith();
    fireEvent.click(within(slotArticle('breakfast')).getByText('Сменить'));

    expect(context.openMeal).toHaveBeenCalledWith('breakfast');
  });

  it('opens the picker to add an additional dish', () => {
    const context = renderWith();
    const addButtons = within(slotArticle('lunch')).getAllByText('Добавить блюдо');
    fireEvent.click(addButtons[0]);

    expect(context.openMeal).toHaveBeenCalledWith('lunch');
  });

  it('shows the dish modal filtered by slot', () => {
    renderWith({ state: { selectedMeal: 'lunch' } });

    const dialog = screen.getByRole('dialog');
    expect(within(dialog).getByText('Выбери блюдо')).toBeInTheDocument();
    expect(within(dialog).getByText('ОБЕД')).toBeInTheDocument();
    expect(within(dialog).getByText('Индейка')).toBeInTheDocument();
    expect(
      within(dialog).getByText('590 ккал · на 100 г: Б 48 · Ж 12 · У 55')
    ).toBeInTheDocument();
    expect(within(dialog).queryByText('Омлет')).not.toBeInTheDocument();
    expect(within(dialog).getByLabelText('Порция, г')).toHaveValue(100);
  });

  it('closes the picker', () => {
    const context = renderWith({ state: { selectedMeal: 'lunch' } });
    fireEvent.click(within(screen.getByRole('dialog')).getByLabelText('Закрыть'));

    expect(context.closeMeal).toHaveBeenCalled();
  });

  it('selects a dish in the modal with default portion', () => {
    const context = renderWith({ state: { selectedMeal: 'lunch' } });
    fireEvent.click(within(screen.getByRole('dialog')).getByText('Выбрать'));

    return waitFor(() =>
      expect(context.selectMeal).toHaveBeenCalledWith(
        'lunch',
        dishes[1],
        '100'
      )
    );
  });

  it('selects a dish with a custom portion', async () => {
    const context = renderWith({ state: { selectedMeal: 'breakfast' } });
    const dialog = screen.getByRole('dialog');
    fireEvent.change(within(dialog).getByLabelText('Порция, г'), {
      target: { value: '250' },
    });
    fireEvent.click(within(dialog).getByText('Выбрать'));

    await waitFor(() =>
      expect(context.selectMeal).toHaveBeenCalledWith(
        'breakfast',
        dishes[0],
        '250',
        7
      )
    );
  });

  it('replaces the existing slot entry when changing a dish', async () => {
    const context = renderWith({ state: { selectedMeal: 'breakfast' } });
    fireEvent.click(within(screen.getByRole('dialog')).getByText('Выбрать'));

    await waitFor(() =>
      expect(context.selectMeal).toHaveBeenCalledWith(
        'breakfast',
        dishes[0],
        '100',
        7
      )
    );
  });

  it('adds an extra dish when the picker is opened in add mode', async () => {
    const context = makeContext();
    useApp.mockReturnValue(context);
    const { rerender } = render(<Nutrition />);
    fireEvent.click(within(slotArticle('breakfast')).getAllByText('Добавить блюдо')[0]);
    expect(context.openMeal).toHaveBeenCalledWith('breakfast');

    context.state = { ...context.state, selectedMeal: 'breakfast' };
    useApp.mockReturnValue(context);
    rerender(<Nutrition />);
    fireEvent.click(within(screen.getByRole('dialog')).getByText('Выбрать'));

    await waitFor(() =>
      expect(context.selectMeal).toHaveBeenCalledWith(
        'breakfast',
        dishes[0],
        '100'
      )
    );
  });

  it('shows an empty slot message when no dishes match', () => {
    renderWith({ state: { selectedMeal: 'snack', dishes: [] } });
    expect(
      screen.getByText(/Нет блюд для этого приёма пищи/)
    ).toBeInTheDocument();
  });

  it('includes any-slot dishes in the picker', () => {
    renderWith({
      state: {
        selectedMeal: 'snack',
        dishes: [
          { id: 50, name: 'Универсальный салат', meal_slot: 'any', kcal: 150 },
        ],
      },
    });
    const dialog = screen.getByRole('dialog');
    expect(within(dialog).getByText('Универсальный салат')).toBeInTheDocument();
    expect(within(dialog).getByText(/150 ккал/)).toBeInTheDocument();
  });

  it('shows English slot label in the modal', () => {
    renderWith({
      t: (_ru, en) => en,
      state: { selectedMeal: 'snack', language: 'en' },
    });
    expect(screen.getByText('SNACK')).toBeInTheDocument();
  });

  it('shows fallback slot label for an unknown slot', () => {
    renderWith({ state: { selectedMeal: 'custom' } });
    expect(screen.getByText('CUSTOM')).toBeInTheDocument();
  });

  it('adds a custom dish with all fields', async () => {
    const context = renderWith();
    const form = screen.getByText('Добавить своё блюдо').closest('section');
    fireEvent.change(within(form).getByLabelText('Название'), {
      target: { value: 'Сырники' },
    });
    fireEvent.change(within(form).getByLabelText('Калории, ккал'), {
      target: { value: '410' },
    });
    fireEvent.change(within(form).getByLabelText('Белки на 100 г'), {
      target: { value: '26' },
    });
    fireEvent.change(within(form).getByLabelText('Жиры на 100 г'), {
      target: { value: '14' },
    });
    fireEvent.change(within(form).getByLabelText('Углеводы на 100 г'), {
      target: { value: '40' },
    });
    fireEvent.click(within(form).getByText('Добавить в каталог'));

    await waitFor(() =>
      expect(context.addDishToCatalog).toHaveBeenCalledWith({
        name: 'Сырники',
        kcal: 410,
        protein_g: 26,
        fat_g: 14,
        carbs_g: 40,
        meal_slot: 'any',
          })
    );
    await waitFor(() =>
      expect(within(form).getByLabelText('Название')).toHaveValue('')
    );
    expect(within(form).getByLabelText('Калории, ккал')).toHaveValue(null);
  });

  it('omits empty and invalid macros when adding a dish', async () => {
    const context = renderWith();
    const form = screen.getByText('Добавить своё блюдо').closest('section');
    fireEvent.change(within(form).getByLabelText('Название'), {
      target: { value: 'Вода' },
    });
    fireEvent.change(within(form).getByLabelText('Калории, ккал'), {
      target: { value: '-5' },
    });
    fireEvent.change(within(form).getByLabelText('Белки на 100 г'), {
      target: { value: '-1' },
    });
    fireEvent.click(within(form).getByText('Добавить в каталог'));

    await waitFor(() =>
      expect(context.addDishToCatalog).toHaveBeenCalledWith({
        name: 'Вода',
        kcal: 0,
        meal_slot: 'any',
      })
    );
  });

  it('requests a dish name before adding', async () => {
    const context = renderWith();
    fireEvent.click(screen.getByText('Добавить в каталог'));

    expect(context.notify).toHaveBeenCalledWith('Введите название блюда');
    expect(context.addDishToCatalog).not.toHaveBeenCalled();
  });

  it('rejects profane dish names on the client', async () => {
    const context = renderWith();
    fireEvent.change(document.getElementById('customName'), {
      target: { value: 'Блядский суп' },
    });
    fireEvent.click(screen.getByText('Добавить в каталог'));

    expect(context.notify).toHaveBeenCalledWith(
      'Название содержит недопустимые слова'
    );
    expect(context.addDishToCatalog).not.toHaveBeenCalled();
  });

  it('keeps the dish form when adding fails', async () => {
    const context = renderWith({
      addDishToCatalog: vi.fn().mockResolvedValue(false),
    });
    fireEvent.change(document.getElementById('customName'), {
      target: { value: 'Отклонённое блюдо' },
    });
    fireEvent.click(screen.getByText('Добавить в каталог'));

    await waitFor(() => expect(context.addDishToCatalog).toHaveBeenCalled());
    expect(document.getElementById('customName').value).toBe('Отклонённое блюдо');
  });

  it('hides the dish submit button when editing is not allowed', () => {
    renderWith({ canEdit: false });
    expect(screen.queryByText('Добавить в каталог')).not.toBeInTheDocument();
  });

  it('asks AI for a menu', () => {
    const context = renderWith();
    fireEvent.click(screen.getByText('Спросить AI'));

    expect(context.quickAI).toHaveBeenCalledWith('Составь меню на сегодня');
  });

  it('routes goal chip to survey', () => {
    const context = renderWith();
    fireEvent.click(screen.getByRole('button', { name: /Цель/ }));
    expect(context.go).toHaveBeenCalledWith('survey');
  });

  it('uses profile goalCalories when nutritionGoals is empty', () => {
    renderWith({
      state: {
        nutritionGoals: {},
        profile: { goalCalories: 2500 },
      },
    });
    expect(screen.getByText(/2 500/)).toBeInTheDocument();
  });

  it('uses survey goals when available', () => {
    renderWith({ state: { survey: { goals: ['Похудеть'] } } });
    expect(screen.getByText(/Похудеть/)).toBeInTheDocument();
  });

  it('shows goal label as not set when no survey or profile goal', () => {
    renderWith({ state: { survey: { goals: [] }, profile: {} } });
    expect(screen.getByText(/не задана/)).toBeInTheDocument();
  });

  it('shows an empty progress bar when no calorie goal is set', () => {
    renderWith({
      state: {
        nutritionGoals: {},
        profile: {},
        nutritionData: { day: { calories: 100, goal: 0 } },
      },
    });
    expect(document.querySelector('.fp-progress-line i').style.width).toBe('0%');
  });

  it('renders fallback values when optional state is missing', () => {
    renderWith({
      t: (_ru, en) => en,
      state: {
        meals: undefined,
        dishes: undefined,
        mealSlots: [],
        nutritionPeriod: undefined,
        nutritionData: undefined,
        mealsList: undefined,
        nutritionGoals: undefined,
        survey: undefined,
        profile: undefined,
      },
    });

    expect(screen.getByText('Plan your menu for a day, week or month.')).toBeInTheDocument();
    expect(screen.getByText(/No meal slots yet/)).toBeInTheDocument();
    expect(screen.getByText(/not set/)).toBeInTheDocument();
  });

  it('shows fallback when slot has no entries', () => {
    renderWith({
      state: {
        meals: { breakfast: { ...meals.breakfast, title: undefined } },
        mealsList: [],
      },
    });
    expect(screen.getAllByText(/не выбрано/).length).toBeGreaterThan(0);
  });

  it('renders slots from mealSlots state', () => {
    renderWith({
      state: {
        meals: {},
        mealsList: [],
        dishes: [],
        language: 'ru',
      },
    });
    expect(within(slotArticle('breakfast')).getByText('Завтрак')).toBeInTheDocument();
    expect(within(slotArticle('snack')).getByText('Полдник')).toBeInTheDocument();
  });

  it('supports entries with missing fields', () => {
    renderWith({
      state: {
        mealsList: [{ id: 30, name: 'Простое блюдо', meal_slot: 'dinner' }],
      },
    });
    const entry = screen.getByText('Простое блюдо').closest('.meal-entry');
    expect(within(entry).getByText('0 г')).toBeInTheDocument();
    expect(within(entry).getByText(/0 ккал/)).toBeInTheDocument();
  });
});
