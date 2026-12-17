import {
  act,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from '@testing-library/react';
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
    macros: 'Б 18 г · Ж 12 г · У 60 г',
  },
  lunch: {
    label: 'Обед',
    icon: 'fa-bowl-food',
    time: '13:20',
    title: 'Курица с рисом',
    kcal: 650,
    macros: 'Б 42 г · Ж 18 г · У 72 г',
  },
  snack: {
    label: 'Полдник',
    icon: 'fa-apple-whole',
    time: '16:30',
    title: 'Яблоко',
    kcal: 95,
    macros: 'Б 1 г · Ж 0 г · У 24 г',
  },
  dinner: {
    label: 'Ужин',
    icon: 'fa-fish',
    time: '19:30',
    title: 'Лосось',
    kcal: 520,
    macros: 'Б 38 г · Ж 24 г · У 30 г',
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
    image_url: '',
  },
  {
    id: 2,
    name: 'Индейка',
    meal_slot: 'lunch',
    kcal: 590,
    protein_g: 48,
    fat_g: 12,
    carbs_g: 55,
    image_url: '',
  },
  {
    id: 3,
    name: 'Треска',
    meal_slot: 'dinner',
    kcal: 430,
    protein_g: 34,
    fat_g: 9,
    carbs_g: 26,
    image_url: '',
  },
];

function makeContext(overrides = {}) {
  const { state: stateOverrides, t: tOverride, ...rest } = overrides;
  return {
    state: {
      language: 'ru',
      meals,
      dishes,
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
      mealsList: [{ id: 1, name: 'Яйца', calories: 200, time: '08:00' }],
      selectedMeal: null,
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
    openMeal: vi.fn(),
    closeMeal: vi.fn(),
    selectMeal: vi.fn(),
    setNutritionPeriod: vi.fn(),
    quickAI: vi.fn(),
    createMeal: vi.fn().mockResolvedValue(true),
    removeMeal: vi.fn().mockResolvedValue(true),
    updateMeal: vi.fn().mockResolvedValue(true),
    addDishToCatalog: vi.fn().mockResolvedValue(true),
    saveNutritionGoals: vi.fn(),
    drinkWater: vi.fn(),
    ...rest,
  };
}

describe('Nutrition', () => {
  it('renders the nutrition plan and loads meals', () => {
    const context = makeContext();
    useApp.mockReturnValue(context);

    render(<Nutrition />);

    expect(context.loadMeals).toHaveBeenCalled();
    expect(screen.getByText('План питания')).toBeInTheDocument();
    expect(screen.getByText('1 685')).toBeInTheDocument();
    expect(screen.getByText(/Овсянка/)).toBeInTheDocument();
    expect(screen.getByText(/Курица с рисом/)).toBeInTheDocument();
    expect(screen.getByText(/Лосось/)).toBeInTheDocument();
    expect(screen.getByText('Яйца')).toBeInTheDocument();
  });

  it('switches the nutrition period', () => {
    const context = makeContext();
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    fireEvent.click(screen.getByRole('button', { name: 'Неделя' }));

    expect(context.setNutritionPeriod).toHaveBeenCalledWith('week');
  });

  it('opens the meal picker for a slot', () => {
    const context = makeContext();
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    fireEvent.click(screen.getAllByText('Сменить')[0]);

    expect(context.openMeal).toHaveBeenCalledWith('breakfast');
  });

  it('selects a dish from the catalog', () => {
    const context = makeContext();
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    fireEvent.click(screen.getAllByText('Выбрать')[0]);

    expect(context.selectMeal).toHaveBeenCalledWith(
      'breakfast',
      'Омлет',
      350,
      'Б 24 г · Ж 22 г · У 6 г',
      ''
    );
  });

  it('adds a meal from the diary form', async () => {
    const context = makeContext();
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    const diary = screen.getByText('Добавить в дневник').closest('section');
    fireEvent.change(within(diary).getByLabelText('Название'), {
      target: { value: 'Рис' },
    });
    fireEvent.change(within(diary).getByLabelText('Калории'), {
      target: { value: '300' },
    });
    fireEvent.change(within(diary).getByLabelText('Время'), {
      target: { value: '12:00' },
    });
    fireEvent.click(screen.getByText('Добавить в дневник'));

    await waitFor(() =>
      expect(context.createMeal).toHaveBeenCalledWith('Рис', 300, '12:00')
    );
  });

  it('asks for a name instead of adding an empty diary entry', () => {
    const context = makeContext({ state: { mealsList: [] } });
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    fireEvent.click(screen.getByText('Добавить в дневник'));

    expect(context.createMeal).not.toHaveBeenCalled();
    expect(context.notify).toHaveBeenCalledWith('Введите название блюда');
  });

  it('removes a meal from the diary', () => {
    const context = makeContext();
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    fireEvent.click(screen.getByLabelText('Удалить'));

    expect(context.removeMeal).toHaveBeenCalledWith(1);
  });

  it('asks AI for a menu', () => {
    const context = makeContext();
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    fireEvent.click(screen.getByText('Спросить AI'));

    expect(context.go).toHaveBeenCalledWith('ai');
    expect(context.quickAI).toHaveBeenCalledWith('Составь меню на сегодня');
  });

  it('shows the dish modal for the selected slot', () => {
    const context = makeContext({ state: { selectedMeal: 'lunch' } });
    useApp.mockReturnValue(context);

    render(<Nutrition />);

    const dialog = screen.getByRole('dialog');
    expect(within(dialog).getByText('Выбери блюдо')).toBeInTheDocument();
    expect(within(dialog).getByText('Индейка')).toBeInTheDocument();
    fireEvent.click(within(dialog).getByLabelText('Закрыть'));

    expect(context.closeMeal).toHaveBeenCalled();
  });

  it('selects a dish in the modal', () => {
    const context = makeContext({ state: { selectedMeal: 'lunch' } });
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    const dialog = screen.getByRole('dialog');
    fireEvent.click(within(dialog).getByText('Выбрать'));

    expect(context.selectMeal).toHaveBeenCalledWith(
      'lunch',
      'Индейка',
      590,
      'Б 48 г · Ж 12 г · У 55 г',
      ''
    );
  });

  it('updates the dish search query', () => {
    const context = makeContext();
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    const search = screen.getByLabelText('Поиск блюда в каталоге');
    fireEvent.change(search, { target: { value: 'омлет' } });

    expect(search.value).toBe('омлет');
    expect(screen.getByText('Омлет')).toBeInTheDocument();
    expect(screen.queryByText('Индейка')).not.toBeInTheDocument();
  });

  it('adds a custom dish to the personal catalog', async () => {
    const context = makeContext();
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    const form = screen.getByText('Добавить своё блюдо').closest('section');
    fireEvent.change(within(form).getByLabelText('Название'), {
      target: { value: 'Сырники' },
    });
    fireEvent.change(within(form).getByLabelText('Калории, ккал'), {
      target: { value: '410' },
    });
    fireEvent.change(within(form).getByLabelText('Белки, г'), {
      target: { value: '26' },
    });
    fireEvent.change(within(form).getByLabelText('Жиры, г'), {
      target: { value: '14' },
    });
    fireEvent.change(within(form).getByLabelText('Углеводы, г'), {
      target: { value: '40' },
    });
    fireEvent.click(within(form).getByText('Добавить в каталог'));

    expect(context.addDishToCatalog).toHaveBeenCalledWith({
      name: 'Сырники',
      kcal: 410,
      protein_g: 26,
      fat_g: 14,
      carbs_g: 40,
      meal_slot: 'breakfast',
      image_url: '',
    });
    await waitFor(() =>
      expect(within(form).getByLabelText('Название')).toHaveValue('')
    );
  });

  it('renders an empty diary when there are no entries', () => {
    const context = makeContext({ state: { mealsList: null } });
    useApp.mockReturnValue(context);

    render(<Nutrition />);

    expect(screen.getByText('Записей пока нет')).toBeInTheDocument();
  });

  it('renders macrosLine with missing macro fields', () => {
    const context = makeContext({
      state: {
        dishes: [{ id: 99, name: 'Тест', protein_g: undefined, fat_g: null, carbs_g: undefined }],
      },
    });
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    expect(screen.getByText(/Б 0 г · Ж 0 г · У 0 г/)).toBeInTheDocument();
  });

  it('renders macrosLine with all macro fields', () => {
    const context = makeContext({
      state: {
        dishes: [{ id: 100, name: 'Тест', protein_g: 25, fat_g: 15, carbs_g: 45 }],
      },
    });
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    expect(screen.getByText(/Б 25 г · Ж 15 г · У 45 г/)).toBeInTheDocument();
  });


  it('uses profile goalCalories when nutritionGoals is empty', () => {
    const context = makeContext({
      state: {
        nutritionGoals: {},
        profile: { goalCalories: 2500 },
      },
    });
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    expect(screen.getByText(/2 500/)).toBeInTheDocument();
  });

  it('uses survey goals when available', () => {
    const context = makeContext({
      state: {
        nutritionGoals: {},
        survey: { goals: ['Похудеть'] },
      },
    });
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    expect(screen.getByText(/Похудеть/)).toBeInTheDocument();
  });

  it('shows goal label as not set when no survey or profile goal', () => {
    const context = makeContext({
      state: {
        nutritionGoals: {},
        survey: { goals: [] },
        profile: {},
      },
    });
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    expect(screen.getByText(/не задана/)).toBeInTheDocument();
  });

  it('edits an existing meal from the diary', async () => {
    const context = makeContext();
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    fireEvent.click(screen.getByText('Изменить'));

    const allNameInputs = screen.getAllByLabelText('Название');
    const diaryNameInput = allNameInputs[allNameInputs.length - 1];
    fireEvent.change(diaryNameInput, {
      target: { value: 'Обновлённый Омлет' },
    });
    const allCalorieInputs = screen.getAllByLabelText('Калории');
    fireEvent.change(allCalorieInputs[allCalorieInputs.length - 1], {
      target: { value: '400' },
    });
    const allTimeInputs = screen.getAllByLabelText('Время');
    fireEvent.change(allTimeInputs[allTimeInputs.length - 1], {
      target: { value: '09:00' },
    });
    fireEvent.click(screen.getAllByText('Сохранить')[0]);

    await waitFor(() =>
      expect(context.updateMeal).toHaveBeenCalledWith(1, {
        name: 'Обновлённый Омлет',
        calories: 400,
        time: '09:00',
      })
    );
  });

  it('keeps diary form values when updateMeal returns false', async () => {
    const context = makeContext({
      updateMeal: vi.fn().mockResolvedValue(false),
    });
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    fireEvent.click(screen.getByText('Изменить'));

    const allNameInputs = screen.getAllByLabelText('Название');
    const diaryNameInput = allNameInputs[allNameInputs.length - 1];
    fireEvent.change(diaryNameInput, {
      target: { value: 'Обновлённый Омлет' },
    });

    fireEvent.click(screen.getAllByText('Сохранить')[0]);

    await waitFor(() => expect(context.updateMeal).toHaveBeenCalled());
    expect(diaryNameInput.value).toBe('Обновлённый Омлет');
  });

  it('adds a meal with fallback time', async () => {
    const context = makeContext();
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    const diary = screen.getByText('Добавить в дневник').closest('section');
    fireEvent.change(within(diary).getByLabelText('Название'), {
      target: { value: 'Гречка' },
    });
    fireEvent.change(within(diary).getByLabelText('Калории'), {
      target: { value: '250' },
    });
    fireEvent.click(screen.getByText('Добавить в дневник'));

    await waitFor(() =>
      expect(context.createMeal).toHaveBeenCalledWith('Гречка', 250, expect.any(String))
    );
  });

  it('handles photo upload without file', () => {
    const context = makeContext();
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    const form = screen.getByText('Добавить своё блюдо').closest('section');
    const fileInput = form.querySelector('input[type="file"]');
    fireEvent.change(fileInput, { target: { files: [] } });
    expect(context.notify).not.toHaveBeenCalled();
  });

  it('rejects photo larger than 300KB', () => {
    const context = makeContext();
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    const form = screen.getByText('Добавить своё блюдо').closest('section');
    const fileInput = form.querySelector('input[type="file"]');
    const bigFile = new File(['x'.repeat(300_001)], 'big.jpg', { type: 'image/jpeg' });
    fireEvent.change(fileInput, { target: { files: [bigFile] } });
    expect(context.notify).toHaveBeenCalledWith('Фото слишком большое (макс. 300 КБ)');
  });

  it('reads photo as data URL', () => {
    const context = makeContext();
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    const form = screen.getByText('Добавить своё блюдо').closest('section');
    const fileInput = form.querySelector('input[type="file"]');
    const smallFile = new File(['hello'], 'small.jpg', { type: 'image/jpeg' });
    fireEvent.change(fileInput, { target: { files: [smallFile] } });
    expect(context.notify).not.toHaveBeenCalledWith(expect.stringContaining('слишком большое'));
  });

  it('rejects empty dish name when adding to catalog', () => {
    const context = makeContext();
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    const form = screen.getByText('Добавить своё блюдо').closest('section');
    fireEvent.click(within(form).getByText('Добавить в каталог'));
    expect(context.notify).toHaveBeenCalledWith('Введите название блюда');
    expect(context.addDishToCatalog).not.toHaveBeenCalled();
  });

  it('adds custom dish with all fields', async () => {
    const context = makeContext();
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    const form = screen.getByText('Добавить своё блюдо').closest('section');
    fireEvent.change(within(form).getByLabelText('Название'), {
      target: { value: 'Тестовое блюдо' },
    });
    fireEvent.change(within(form).getByLabelText('Калории, ккал'), {
      target: { value: '500' },
    });
    fireEvent.change(within(form).getByLabelText('Белки, г'), {
      target: { value: '30' },
    });
    fireEvent.change(within(form).getByLabelText('Жиры, г'), {
      target: { value: '10' },
    });
    fireEvent.change(within(form).getByLabelText('Углеводы, г'), {
      target: { value: '40' },
    });
    fireEvent.change(within(form).getByLabelText('Приём пищи (необязательно)'), {
      target: { value: 'lunch' },
    });
    fireEvent.click(within(form).getByText('Добавить в каталог'));

    expect(context.addDishToCatalog).toHaveBeenCalledWith({
      name: 'Тестовое блюдо',
      kcal: 500,
      protein_g: 30,
      fat_g: 10,
      carbs_g: 40,
      meal_slot: 'lunch',
      image_url: '',
    });
    expect(context.addDishToCatalog).toHaveBeenCalledTimes(1);
    await waitFor(() =>
      expect(within(form).getByLabelText('Название')).toHaveValue('')
    );
  });

  it('resets dish form after successful add', async () => {
    const context = makeContext();
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    const form = screen.getByText('Добавить своё блюдо').closest('section');
    fireEvent.change(within(form).getByLabelText('Название'), {
      target: { value: 'Тест' },
    });
    fireEvent.click(within(form).getByText('Добавить в каталог'));
    expect(context.addDishToCatalog).toHaveBeenCalled();
    await waitFor(() => {
      expect(within(form).getByLabelText('Название')).toHaveValue('');
    });
  });

  it('shows goal button with go to survey', () => {
    const context = makeContext();
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    fireEvent.click(screen.getByRole('button', { name: /Цель/ }));
    expect(context.go).toHaveBeenCalledWith('survey');
  });

  it('formats display calories and goal calories', () => {
    const context = makeContext();
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    expect(screen.getByText('1 685')).toBeInTheDocument();
    expect(screen.getByText(/2 350/)).toBeInTheDocument();
  });

  it('shows fallback when meal title is missing', () => {
    const context = makeContext({
      state: {
        meals: { breakfast: { ...meals.breakfast, title: undefined } },
      },
    });
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    expect(screen.getAllByText(/не выбрано/)[0]).toBeInTheDocument();
  });

  it('shows macros when present', () => {
    const context = makeContext();
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    expect(screen.getByText(/Б 18 г · Ж 12 г · У 60 г/)).toBeInTheDocument();
  });

  it('shows nothing found message with query', () => {
    const context = makeContext({ state: { dishes: [] } });
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    const search = screen.getByLabelText('Поиск блюда в каталоге');
    fireEvent.change(search, { target: { value: 'xyz' } });
    expect(screen.getByText('Ничего не найдено по запросу')).toBeInTheDocument();
  });

  it('shows empty catalog message without query', () => {
    const context = makeContext({ state: { dishes: [] } });
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    expect(screen.getByText('Каталог пуст. Добавьте своё блюдо ниже.')).toBeInTheDocument();
  });

  it('routes dish to correct slot based on meal_slot', () => {
    const context = makeContext({
      state: {
        dishes: [
          { id: 10, name: 'Завтрачное', meal_slot: 'breakfast', kcal: 100 },
          { id: 11, name: 'Обеденное', meal_slot: 'lunch', kcal: 200 },
        ],
      },
    });
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    expect(screen.getByText('Завтрачное')).toBeInTheDocument();
    expect(screen.getByText('Обеденное')).toBeInTheDocument();
  });

  it('shows photo added state in dish form', () => {
    const context = makeContext();
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    const form = screen.getByText('Добавить своё блюдо').closest('section');
    const fileInput = form.querySelector('input[type="file"]');
    const smallFile = new File(['hello'], 'small.jpg', { type: 'image/jpeg' });
    fireEvent.change(fileInput, { target: { files: [smallFile] } });
    expect(context.notify).not.toHaveBeenCalledWith(expect.stringContaining('слишком большое'));
  });

  it('shows diary entry with edit handler', () => {
    const context = makeContext({
      state: {
        mealsList: [{ id: 10, name: 'Тестовый обед', calories: 450, time: '13:00' }],
      },
    });
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    expect(screen.getByText('Тестовый обед')).toBeInTheDocument();
    expect(screen.getByText(/450/)).toBeInTheDocument();
    fireEvent.click(screen.getByText('Изменить'));
    expect(screen.getByText('Сохранить')).toBeInTheDocument();
  });

  it('shows Save button when editing meal', () => {
    const context = makeContext({
      state: {
        mealsList: [{ id: 10, name: 'Обед', calories: 450, time: '13:00' }],
      },
    });
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    fireEvent.click(screen.getByText('Изменить'));
    expect(screen.getByText('Сохранить')).toBeInTheDocument();
  });

  it('shows slot label fallback', () => {
    const context = makeContext({
      state: {
        selectedMeal: 'snack',
        language: 'en',
      },
    });
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    expect(screen.getByText('SNACK')).toBeInTheDocument();
  });

  it('shows the photo preview and replace label after upload', async () => {
    const context = makeContext();
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    const form = screen.getByText('Добавить своё блюдо').closest('section');
    const fileInput = form.querySelector('input[type="file"]');
    fireEvent.change(fileInput, {
      target: { files: [new File(['hello'], 'small.jpg', { type: 'image/jpeg' })] },
    });

    expect(await screen.findByText(/Фото добавлено/)).toBeInTheDocument();
    const img = form.querySelector('img');
    expect(img).not.toBeNull();
    expect(img.getAttribute('src')).toContain('data:image');
  });

  it('prefills the edit form with defaults for incomplete diary entries', () => {
    const context = makeContext({
      state: { mealsList: [{ name: 'Без id' }] },
    });
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    fireEvent.click(screen.getByText('Изменить'));

    const nameInputs = screen.getAllByLabelText('Название');
    const timeInputs = screen.getAllByLabelText('Время');
    expect(nameInputs[nameInputs.length - 1]).toHaveValue('Без id');
    expect(timeInputs[timeInputs.length - 1]).toHaveValue('');
  });

  it('shows the slot label fallback for an unknown meal slot', () => {
    const context = makeContext({
      state: { selectedMeal: 'custom', language: 'ru' },
    });
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    expect(screen.getByText('CUSTOM')).toBeInTheDocument();
  });

  it('shows an empty progress bar when no calorie goal is set', () => {
    const context = makeContext({
      state: {
        nutritionGoals: {},
        profile: {},
        nutritionData: { day: { calories: 100, goal: 0 } },
      },
    });
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    expect(document.querySelector('.fp-progress-line i').style.width).toBe('0%');
  });

  it('shows no dishes for meal slot message', () => {
    const context = makeContext({
      state: { selectedMeal: 'snack', dishes: [] },
    });
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    expect(screen.getByText(/Нет блюд для этого приёма пищи/)).toBeInTheDocument();
  });

  it('uses fallback state values when optional collections are missing', () => {
    const context = makeContext({
      t: (_ru, en) => en,
      state: {
        meals: undefined,
        dishes: undefined,
        nutritionPeriod: undefined,
        nutritionData: undefined,
        mealsList: undefined,
        nutritionGoals: undefined,
        survey: undefined,
        profile: undefined,
      },
    });
    useApp.mockReturnValue(context);

    render(<Nutrition />);

    expect(screen.getByText('No entries yet')).toBeInTheDocument();
    expect(screen.getByText(/not set/)).toBeInTheDocument();
  });

  it('filters a catalog dish that has no name', () => {
    const context = makeContext({
      t: (_ru, en) => en,
      state: { dishes: [{ id: 9, kcal: 100 }] },
    });
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    const search = document.getElementById('mealSearch');
    fireEvent.change(search, { target: { value: 'abc' } });

    expect(screen.getByText('Nothing matches your query')).toBeInTheDocument();
  });

  it('adds a diary meal with empty calories and default time', async () => {
    const context = makeContext({
      t: (_ru, en) => en,
      state: { mealsList: [] },
    });
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    const nameInput = document.querySelector('input[aria-label="Name"]');
    fireEvent.change(nameInput, { target: { value: 'Water' } });
    fireEvent.click(screen.getByRole('button', { name: 'Add to diary' }));

    await waitFor(() =>
      expect(context.createMeal).toHaveBeenCalledWith(
        'Water',
        0,
        expect.any(String)
      )
    );
  });

  it('clears the preview when FileReader result is not a string', () => {
    const OriginalFileReader = globalThis.FileReader;
    class MockFileReader {
      readAsDataURL() {
        this.result = 42;
        this.onload();
      }
    }
    globalThis.FileReader = MockFileReader;
    try {
      const context = makeContext({ t: (_ru, en) => en });
      useApp.mockReturnValue(context);

      render(<Nutrition />);
      const form = screen.getByText('Add your own dish').closest('section');
      const fileInput = form.querySelector('input[type="file"]');
      fireEvent.change(fileInput, {
        target: {
          files: [new File(['hello'], 'small.jpg', { type: 'image/jpeg' })],
        },
      });

      expect(form.querySelector('img')).toBeNull();
    } finally {
      globalThis.FileReader = OriginalFileReader;
    }
  });

  it('submits an empty dish slot as any', async () => {
    const context = makeContext({ t: (_ru, en) => en });
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    fireEvent.change(document.getElementById('customName'), {
      target: { value: 'Soup' },
    });
    fireEvent.change(document.getElementById('customSlot'), {
      target: { value: '' },
    });
    fireEvent.click(screen.getByRole('button', { name: 'Add to catalog' }));

    await waitFor(() =>
      expect(context.addDishToCatalog).toHaveBeenCalledWith(
        expect.objectContaining({ name: 'Soup', meal_slot: 'any' })
      )
    );
  });

  it('keeps dish form values when addDishToCatalog returns false', async () => {
    const context = makeContext({
      t: (_ru, en) => en,
      addDishToCatalog: vi.fn().mockResolvedValue(false),
    });
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    fireEvent.change(document.getElementById('customName'), {
      target: { value: 'Rejected dish' },
    });
    fireEvent.click(screen.getByRole('button', { name: 'Add to catalog' }));

    await waitFor(() => expect(context.addDishToCatalog).toHaveBeenCalled());
    expect(document.getElementById('customName').value).toBe('Rejected dish');
  });

  it('routes a dish without meal_slot to breakfast when chosen', () => {
    const context = makeContext({
      t: (_ru, en) => en,
      state: {
        selectedMeal: null,
        dishes: [{ id: 9, name: 'No slot', kcal: 100 }],
      },
    });
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    fireEvent.click(screen.getByRole('button', { name: 'Choose' }));

    expect(context.selectMeal).toHaveBeenCalledWith(
      'breakfast',
      'No slot',
      100,
      expect.any(String),
      ''
    );
  });

  it('keeps diary form values when createMeal returns false', async () => {
    let resolveCreateMeal;
    const createMeal = vi.fn(
      () =>
        new Promise((resolve) => {
          resolveCreateMeal = resolve;
        })
    );
    const context = makeContext({
      t: (_ru, en) => en,
      state: { mealsList: [] },
      createMeal,
    });
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    const nameInput = document.querySelector('input[aria-label="Name"]');
    const caloriesInput = document.querySelector('input[aria-label="Calories"]');
    fireEvent.change(nameInput, { target: { value: 'Tea' } });
    fireEvent.change(caloriesInput, { target: { value: '50' } });
    fireEvent.click(screen.getByRole('button', { name: 'Add to diary' }));

    await waitFor(() => expect(createMeal).toHaveBeenCalled());
    await act(async () => {
      resolveCreateMeal(false);
    });
    await new Promise((resolve) => setTimeout(resolve, 20));
    expect(nameInput.value).toBe('Tea');
    expect(caloriesInput.value).toBe('50');
  });

  it('prefills missing diary name with an empty string', () => {
    const context = makeContext({
      t: (_ru, en) => en,
      state: { mealsList: [{ id: 5, calories: 100 }] },
    });
    useApp.mockReturnValue(context);

    render(<Nutrition />);
    fireEvent.click(screen.getByRole('button', { name: 'Edit' }));

    expect(document.querySelector('input[aria-label="Name"]').value).toBe('');
    expect(document.querySelector('input[aria-label="Calories"]').value).toBe('100');
    expect(document.querySelector('input[aria-label="Time"]').value).toBe('');
  });
});
