import { useEffect, useState } from 'react';
import DishCard from '../components/DishCard';
import Modal from '../components/Modal';
import WaterTracker from '../components/WaterTracker';
import { useApp } from '../contexts/AppContext';
import { containsProfanity } from '../utils/profanity';

const SLOTS = ['breakfast', 'lunch', 'snack', 'dinner'];

const SLOT_META = {
  breakfast: { labels: ['Завтрак', 'Breakfast'], icon: 'fa-mug-hot', time: '08:00' },
  lunch: { labels: ['Обед', 'Lunch'], icon: 'fa-bowl-food', time: '13:00' },
  snack: { labels: ['Полдник', 'Snack'], icon: 'fa-apple-whole', time: '16:30' },
  dinner: { labels: ['Ужин', 'Dinner'], icon: 'fa-fish', time: '19:00' },
};

const EMPTY_DISH_FORM = {
  name: '',
  kcal: '',
  protein: '',
  fat: '',
  carbs: '',
};

function macrosLine(dish) {
  const p = dish?.protein_g ?? 0;
  const f = dish?.fat_g ?? 0;
  const c = dish?.carbs_g ?? 0;
  return `Б ${p} г · Ж ${f} г · У ${c} г`;
}

function nonNegativeInt(value) {
  const parsed = Number.parseInt(value, 10);
  return Number.isFinite(parsed) && parsed > 0 ? parsed : 0;
}

function resolveEntrySlot(entry) {
  if (SLOTS.includes(entry?.meal_slot)) return entry.meal_slot;
  const [hours] = String(entry?.time || '')
    .split(':')
    .map(Number);
  if (!Number.isFinite(hours)) return 'breakfast';
  if (hours < 11) return 'breakfast';
  if (hours < 15) return 'lunch';
  if (hours < 18) return 'snack';
  return 'dinner';
}

function slotLabelFor(slot, t) {
  const meta = SLOT_META[slot];
  return meta ? t(meta.labels[0], meta.labels[1]) : slot;
}

function mealForSlot(slot, mealMap, translate) {
  const meta = SLOT_META[slot] || {
    labels: [slot, slot],
    icon: 'fa-utensils',
    time: '',
  };
  return {
    label: translate(meta.labels[0], meta.labels[1]),
    icon: meta.icon,
    time: meta.time,
    title: '',
    kcal: 0,
    macros: '',
    ...mealMap[slot],
  };
}

export default function Nutrition() {
  const {
    state,
    t,
    go,
    notify,
    canEdit,
    loadMeals,
    loadDishes,
    openMeal,
    closeMeal,
    selectMeal,
    setNutritionPeriod,
    quickAI,
    removeMeal,
    toggleMealEaten,
    addDishToCatalog,
  } = useApp();

  const [dishForm, setDishForm] = useState(EMPTY_DISH_FORM);
  const [pickerGrams, setPickerGrams] = useState('100');
  const [pickerMode, setPickerMode] = useState('replace');

  useEffect(() => {
    loadMeals();
    void loadDishes();
  }, [loadMeals, loadDishes]);

  const now = new Date();
  const locale = state.language === 'en' ? 'en-US' : 'ru-RU';
  const meals = state.meals || {};
  const dishes = state.dishes || [];
  const period = state.nutritionPeriod || 'day';
  const data = state.nutritionData?.[period] || {
    calories: 0,
    goal: 0,
    protein: 0,
    fats: 0,
    carbs: 0,
  };
  const todayEntries = state.mealsList || [];
  const goals = state.nutritionGoals || {};
  const goalCalories =
    goals.calories || state.profile?.goalCalories || data.goal || 0;
  const goalLabel =
    (Array.isArray(state.survey?.goals) && state.survey.goals[0]) ||
    state.profile?.goal ||
    t('не задана', 'not set');

  const displayCalories = data.calories;
  const percentage = goalCalories
    ? Math.min(100, Math.round((displayCalories / goalCalories) * 100))
    : 0;

  const entriesBySlot = {};
  for (const entry of todayEntries) {
    const slot = resolveEntrySlot(entry);
    if (!entriesBySlot[slot]) entriesBySlot[slot] = [];
    entriesBySlot[slot].push(entry);
  }

  const selectedMealSlot = state.selectedMeal;
  const selectedMealData = selectedMealSlot
    ? mealForSlot(selectedMealSlot, meals, t)
    : null;

  const askAIMenu = () => {
    go('ai');
    quickAI(t('Составь меню на сегодня', 'Make a menu for today'));
  };

  const openPicker = (slot, mode) => {
    setPickerMode(mode);
    setPickerGrams('100');
    openMeal(slot);
  };

  const updateDishField = (field) => (event) => {
    const value = event.target.value;
    setDishForm((prev) => ({ ...prev, [field]: value }));
  };

  const submitDish = async () => {
    const name = dishForm.name.trim();
    if (!name) {
      notify(t('Введите название блюда', 'Enter a dish name'));
      return;
    }
    if (containsProfanity(name)) {
      notify(
        t(
          'Название содержит недопустимые слова',
          'Name contains inappropriate words'
        )
      );
      return;
    }
    const ok = await addDishToCatalog({
      name,
      kcal: nonNegativeInt(dishForm.kcal),
      protein_g: nonNegativeInt(dishForm.protein),
      fat_g: nonNegativeInt(dishForm.fat),
      carbs_g: nonNegativeInt(dishForm.carbs),
      meal_slot: 'any',
    });
    if (ok) setDishForm(EMPTY_DISH_FORM);
  };

  const chooseDish = async (dish) => {
    if (!selectedMealSlot) return;
    const existing =
      pickerMode === 'replace' ? (entriesBySlot[selectedMealSlot] || [])[0] : null;
    if (existing?.id) {
      await selectMeal(selectedMealSlot, dish, pickerGrams, existing.id);
    } else {
      await selectMeal(selectedMealSlot, dish, pickerGrams);
    }
  };

  const slotDishes = selectedMealSlot
    ? dishes.filter((dish) => {
        const dishSlot = dish?.meal_slot || 'any';
        return dishSlot === 'any' || dishSlot === selectedMealSlot;
      })
    : [];

  return (
    <section className='nutrition'>
      <div className='page-title'>
        <div className='eyebrow'>SMART NUTRITION</div>
        <h2>{t('Питание', 'Nutrition')}</h2>
        <p>
          {t(
            'Сформируй меню на день, неделю или месяц.',
            'Plan your menu for a day, week or month.'
          )}
        </p>
      </div>

      <section className='date-card'>
        <div>
          <div className='eyebrow'>{t('СЕГОДНЯ', 'TODAY')}</div>
          <strong>{now.toLocaleDateString(locale, { weekday: 'long' })}</strong>
          <p>
            {now.toLocaleDateString(locale, { day: 'numeric', month: 'long' })}
          </p>
        </div>
        <div className='date-number'>{now.getDate()}</div>
      </section>

      <WaterTracker />

      <div className='chips'>
        <button
          type='button'
          className='chip active'
          onClick={() => go('survey')}
        >
          {t('Цель', 'Goal')}: {goalLabel}
        </button>
        <span className='chip'>
          {goalCalories || '—'} {t('ккал', 'kcal')}
        </span>
      </div>

      <section className='fp-nutrition-panel'>
        <h3>{t('План питания', 'Nutrition plan')}</h3>
        <div className='fp-period-tabs'>
          {[
            ['day', t('День', 'Day')],
            ['week', t('Неделя', 'Week')],
            ['month', t('Месяц', 'Month')],
          ].map(([key, label]) => (
            <button
              type='button'
              key={key}
              className={period === key ? 'active' : ''}
              onClick={() => setNutritionPeriod(key)}
            >
              {label}
            </button>
          ))}
        </div>
        <div className='fp-main-number'>
          <div>
            <strong>
              {Number(displayCalories || 0).toLocaleString('ru-RU')}
            </strong>
            <small>{t('ккал в периоде', 'kcal in period')}</small>
          </div>
          <small>
            {t('цель', 'goal')}:{' '}
            {Number(goalCalories || 0).toLocaleString('ru-RU')}{' '}
            {t('ккал', 'kcal')}
          </small>
        </div>
        <div className='fp-progress-line'>
          <i style={{ width: `${percentage}%` }} />
        </div>
        <div className='fp-stats'>
          <div className='fp-stat'>
            <strong>
              {goals.protein || data.protein} {t('г', 'g')}
            </strong>
            <small>{t('белок', 'protein')}</small>
          </div>
          <div className='fp-stat'>
            <strong>
              {goals.fats || data.fats} {t('г', 'g')}
            </strong>
            <small>{t('жиры', 'fats')}</small>
          </div>
          <div className='fp-stat'>
            <strong>
              {goals.carbs || data.carbs} {t('г', 'g')}
            </strong>
            <small>{t('углеводы', 'carbs')}</small>
          </div>
        </div>
      </section>

      <div className='between section'>
        <h3>{t('Меню на сегодня', "Today's menu")}</h3>
        <button type='button' className='link' onClick={askAIMenu}>
          {t('Спросить AI', 'Ask AI')}
        </button>
      </div>
      <section className='meal-plan'>
        {SLOTS.map((slot) => {
          const meal = mealForSlot(slot, meals, t);
          const optional = slot === 'snack';
          const entries = entriesBySlot[slot] || [];
          const eatenCount = entries.filter((entry) => entry.eaten).length;
          return (
            <article
              className={`meal meal-slot ${optional ? 'optional' : ''}`}
              key={slot}
              data-slot={slot}
            >
              <div className='meal-row'>
                <div className='meal-icon'>
                  <i className={`fas ${meal.icon}`} />
                </div>
                <div className='meal-info'>
                  <strong>
                    {meal.label}
                    {optional ? ` · ${t('опционально', 'optional')}` : ''}
                  </strong>
                  <small>
                    {entries.length === 0
                      ? `${meal.title || t('не выбрано', 'not chosen')} · ${meal.kcal} ${t('ккал', 'kcal')}${meal.macros ? ` · ${meal.macros}` : ''}`
                      : `${eatenCount}/${entries.length} ${t('съедено', 'eaten')}`}
                  </small>
                </div>
                <span className='meal-time'>{meal.time}</span>
                <button
                  type='button'
                  className='change'
                  onClick={() => openPicker(slot, 'replace')}
                >
                  {t('Сменить', 'Change')}
                </button>
              </div>

              {entries.length > 0 && (
                <div className='meal-entries'>
                  {entries.map((entry, index) => (
                    <div
                      className={`meal-entry ${entry.eaten ? 'eaten' : ''}`}
                      key={entry.id || `${entry.name}-${index}`}
                    >
                      <div className='meal-entry-info'>
                        <div>
                          <strong>{entry.name}</strong>
                          <span className='meal-grams'>
                            {entry.grams || 0} {t('г', 'g')}
                          </span>
                        </div>
                        <small>
                          {entry.calories || 0} {t('ккал', 'kcal')} ·{' '}
                          {macrosLine(entry)}
                          {entry.time ? ` · ${entry.time}` : ''}
                        </small>
                      </div>
                      <div className='row-buttons'>
                        <button
                          type='button'
                          className={`secondary eaten-toggle ${entry.eaten ? 'active' : ''}`}
                          aria-pressed={Boolean(entry.eaten)}
                          onClick={() => toggleMealEaten(entry)}
                        >
                          {entry.eaten
                            ? t('Снять отметку', 'Unmark eaten')
                            : t('Отметить съеденным', 'Mark eaten')}
                        </button>
                        <button
                          type='button'
                          className='icon'
                          aria-label={t('Удалить', 'Remove')}
                          onClick={() => removeMeal(entry.id)}
                        >
                          <i className='fas fa-trash' />
                        </button>
                      </div>
                    </div>
                  ))}
                </div>
              )}

              <button
                type='button'
                className='meal-add'
                onClick={() => openPicker(slot, 'add')}
              >
                <i className='fas fa-plus' /> {t('Добавить блюдо', 'Add dish')}
              </button>
            </article>
          );
        })}
      </section>

      <section className='card form-card'>
        <h3>{t('Добавить своё блюдо', 'Add your own dish')}</h3>
        <p className='muted' style={{ fontSize: 10, marginTop: -4 }}>
          {t(
            'Блюдо сохранится в ваш личный каталог и будет видно только вам.',
            'The dish is saved to your personal catalog and is visible only to you.'
          )}
        </p>
        <label htmlFor='customName'>{t('Название', 'Name')}</label>
        <input
          id='customName'
          value={dishForm.name}
          onChange={updateDishField('name')}
          placeholder={t('Например, домашний омлет', 'E.g. homemade omelet')}
        />
        <label htmlFor='customKcal'>
          {t('Калории, ккал', 'Calories, kcal')}
        </label>
        <input
          id='customKcal'
          type='number'
          inputMode='numeric'
          min='0'
          value={dishForm.kcal}
          onChange={updateDishField('kcal')}
          placeholder='420'
        />
        <div className='form-row'>
          <div className='field'>
            <label htmlFor='customProtein'>{t('Белки, г', 'Protein, g')}</label>
            <input
              id='customProtein'
              type='number'
              inputMode='numeric'
              min='0'
              value={dishForm.protein}
              onChange={updateDishField('protein')}
              placeholder='30'
            />
          </div>
          <div className='field'>
            <label htmlFor='customFat'>{t('Жиры, г', 'Fat, g')}</label>
            <input
              id='customFat'
              type='number'
              inputMode='numeric'
              min='0'
              value={dishForm.fat}
              onChange={updateDishField('fat')}
              placeholder='18'
            />
          </div>
          <div className='field'>
            <label htmlFor='customCarbs'>{t('Углеводы, г', 'Carbs, g')}</label>
            <input
              id='customCarbs'
              type='number'
              inputMode='numeric'
              min='0'
              value={dishForm.carbs}
              onChange={updateDishField('carbs')}
              placeholder='20'
            />
          </div>
        </div>
        {canEdit && (
          <button
            type='button'
            className='primary full'
            style={{ marginTop: 13 }}
            onClick={submitDish}
          >
            {t('Добавить в каталог', 'Add to catalog')}
          </button>
        )}
      </section>

      {selectedMealSlot && selectedMealData && (
        <Modal
          className='fp-profile-modal'
          label={t('Выбери блюдо', 'Choose a dish')}
          onClose={closeMeal}
        >
          <section className='fp-profile-box'>
            <div className='between'>
              <div>
                <div className='eyebrow'>
                  {slotLabelFor(selectedMealSlot, t).toUpperCase()}
                </div>
                <h3>{t('Выбери блюдо', 'Choose a dish')}</h3>
              </div>
              <button
                type='button'
                className='icon'
                aria-label={t('Закрыть', 'Close')}
                onClick={closeMeal}
              >
                ×
              </button>
            </div>
            <p className='muted' style={{ fontSize: 10, marginTop: -6 }}>
              {t(
                'Выберите блюдо из вашего каталога и укажите порцию.',
                'Pick a dish from your catalog and set the portion.'
              )}
            </p>
            <div className='field'>
              <label htmlFor='portionGrams'>{t('Порция, г', 'Portion, g')}</label>
              <input
                id='portionGrams'
                type='number'
                inputMode='numeric'
                min='1'
                value={pickerGrams}
                onChange={(event) => setPickerGrams(event.target.value)}
              />
            </div>
            {slotDishes.length === 0 ? (
              <p className='muted' style={{ fontSize: 11 }}>
                {t(
                  'Нет блюд для этого приёма пищи. Добавьте блюдо в каталог.',
                  'No dishes for this meal. Add a dish to the catalog.'
                )}
              </p>
            ) : (
              slotDishes.map((dish) => (
                <DishCard
                  key={dish.id}
                  dish={dish}
                  t={t}
                  macrosLine={macrosLine}
                  onChoose={(d) => chooseDish(d)}
                />
              ))
            )}
          </section>
        </Modal>
      )}
    </section>
  );
}
