import { useEffect, useState } from 'react';
import DishCard from '../components/DishCard';
import Modal from '../components/Modal';
import WaterTracker from '../components/WaterTracker';
import { useApp } from '../contexts/AppContext';
import { deleteMealSlot, updateMealSlot } from '../services/api';
import { containsProfanity } from '../utils/profanity';

const SLOT_ICONS = {
  breakfast: 'fa-mug-hot',
  lunch: 'fa-bowl-food',
  snack: 'fa-apple-whole',
  dinner: 'fa-fish',
};

const EMPTY_DISH_FORM = {
  name: '',
  kcal: '',
  protein: '',
  fat: '',
  carbs: '',
};

function nonNegativeInt(value) {
  const parsed = Number.parseInt(value, 10);
  return Number.isFinite(parsed) && parsed > 0 ? parsed : 0;
}

function slotIcon(name) {
  const key = String(name || '').toLowerCase();
  return SLOT_ICONS[key] || 'fa-utensils';
}

function slotLabel(name, t) {
  const labels = {
    breakfast: t('Завтрак', 'Breakfast'),
    lunch: t('Обед', 'Lunch'),
    snack: t('Полдник', 'Snack'),
    dinner: t('Ужин', 'Dinner'),
  };
  return labels[String(name || '').toLowerCase()] || name;
}

function planStatusView(status, t) {
  if (status === 'ready') {
    return (
      <div className='plan-status ready'>
        <span className='badge'>Готово</span>
        <span>{t('План сгенерирован', 'Plan generated')}</span>
      </div>
    );
  }
  if (status === 'failed') {
    return (
      <div className='plan-status failed'>
        <span className='badge'>Ошибка</span>
        <span>
          {t('Не удалось сгенерировать план', 'Failed to generate plan')}
        </span>
      </div>
    );
  }
  if (status === 'generating' || status === 'pending') {
    return (
      <div className='plan-status generating'>
        <span className='badge'>Генерация</span>
        <span>{t('План готовится', 'Plan is being generated')}</span>
      </div>
    );
  }
  return (
    <div className='plan-status empty'>
      <span className='badge'>Нет плана</span>
      <span>{t('План ещё не сгенерирован', 'No plan yet')}</span>
    </div>
  );
}

function planButtonLabel(planUpdating, planCanUpdate, t) {
  if (planUpdating) return t('Обновление…', 'Updating…');
  if (!planCanUpdate) return t('Доступно через 24 ч', 'Available in 24 h');
  return t('Обновить план', 'Update plan');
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
    loadMealSlots,
    loadPlanStatus,
    requestPlanUpdate,
    loadWaterIntake,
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
  const [editingSlot, setEditingSlot] = useState(null);
  const [slotTimeInput, setSlotTimeInput] = useState('');
  const [planUpdating, setPlanUpdating] = useState(false);

  const planStatus = state.planStatus || null;
  const planId = state.planId || null;
  const planNextUpdate = state.planNextUpdate || null;
  const planCanUpdate = Boolean(state.planCanUpdate);

  useEffect(() => {
    loadMeals();
    void loadDishes();
    void loadMealSlots();
    void loadPlanStatus();
    void loadWaterIntake(new Date().toISOString().slice(0, 10));
  }, [loadMeals, loadDishes, loadMealSlots, loadPlanStatus, loadWaterIntake]);

  const now = new Date();
  const locale = state.language === 'en' ? 'en-US' : 'ru-RU';
  const slots = state.mealSlots || [];
  const dishes = state.dishes || [];
  const meals = state.meals || {};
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
    const slot = entry.meal_slot || 'any';
    if (!entriesBySlot[slot]) entriesBySlot[slot] = [];
    entriesBySlot[slot].push(entry);
  }

  const selectedMealSlot = state.selectedMeal;
  const selectedMealData = selectedMealSlot
    ? {
        label: slotLabel(selectedMealSlot, t),
        icon: slotIcon(selectedMealSlot),
        time: '',
        ...meals[selectedMealSlot],
      }
    : null;

  const askAIMenu = () => {
    quickAI(t('Составь меню на сегодня', 'Make a menu for today'));
  };

  const openPicker = (slot, mode) => {
    const found = slots.find(
      (s) => s.ID === slot || s.id === slot || s.slot_id === slot
    );
    setSlotTimeInput(found?.slot_time ? String(found.slot_time) : '');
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
    const payload = {
      name,
      kcal: nonNegativeInt(dishForm.kcal),
      meal_slot: 'any',
    };
    const macroFields = [
      ['protein', 'protein_g'],
      ['fat', 'fat_g'],
      ['carbs', 'carbs_g'],
    ];
    for (const [field, key] of macroFields) {
      const value = nonNegativeInt(dishForm[field]);
      if (value > 0) payload[key] = value;
    }
    const ok = await addDishToCatalog(payload);
    if (ok) setDishForm(EMPTY_DISH_FORM);
  };

  const chooseDish = async (dish) => {
    if (!selectedMealSlot) return;
    const existing =
      pickerMode === 'replace'
        ? (entriesBySlot[selectedMealSlot] || [])[0]
        : null;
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

  const handleSlotTimeChange = (slotId, event) => {
    setSlotTimeInput(event.target.value);
    setEditingSlot(slotId);
  };

  const saveSlotTime = async (slotId) => {
    const found = slots.find(
      (s) => s.ID === slotId || s.id === slotId || s.slot_id === slotId
    );
    if (!found) return;
    const payload = {
      slot_time: slotTimeInput,
      is_active: found.is_active,
      sort_order: found.sort_order || 0,
    };
    try {
      await updateMealSlot(slotId, payload);
      notify(t('Время обновлено', 'Time updated'));
    } catch {
      notify(t('Ошибка обновления времени', 'Failed to update time'));
    }
    setEditingSlot(null);
    void loadMealSlots();
  };

  const toggleSlotActive = async (slot) => {
    const payload = {
      slot_time: slot.slot_time || '',
      is_active: !slot.is_active,
      sort_order: slot.sort_order || 0,
    };
    try {
      await updateMealSlot(slot.ID || slot.id || slot.slot_id, payload);
      void loadMealSlots();
    } catch {
      notify(t('Ошибка изменения активности', 'Failed to change activity'));
    }
  };

  const deleteSlot = async (slotId) => {
    if (
      !window.confirm(t('Удалить этот приём пищи?', 'Delete this meal slot?'))
    ) {
      return;
    }
    try {
      await deleteMealSlot(slotId);
      notify(t('Приём пищи удалён', 'Meal slot deleted'));
      void loadMealSlots();
    } catch (err) {
      notify(
        err.message ||
          t(
            'Нельзя удалить непустой приём пищи',
            'Cannot delete non-empty slot'
          )
      );
    }
  };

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

      <section className='plan-card'>
        <div className='plan-card-header'>
          <div className='eyebrow'>{t('МЕСЯЧНЫЙ ПЛАН', 'MONTHLY PLAN')}</div>
          <h3>{t('Тренировочный план', 'Training plan')}</h3>
        </div>
        <div className='plan-card-body'>
          {planStatus === 'ready' && planId ? (
            <>
              {planStatusView(planStatus, t)}
              <div className='plan-actions'>
                <button
                  type='button'
                  className='secondary'
                  disabled={!planCanUpdate || planUpdating}
                  onClick={async () => {
                    setPlanUpdating(true);
                    try {
                      await requestPlanUpdate();
                    } finally {
                      setPlanUpdating(false);
                    }
                  }}
                >
                  {planButtonLabel(planUpdating, planCanUpdate, t)}
                </button>
              </div>
            </>
          ) : (
            planStatusView(planStatus, t)
          )}
          {planNextUpdate && (
            <small className='muted'>
              {t('Следующее обновление', 'Next update')}:{' '}
              {new Date(planNextUpdate).toLocaleString(locale, {
                day: 'numeric',
                month: 'short',
                hour: '2-digit',
                minute: '2-digit',
              })}
            </small>
          )}
        </div>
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

      {slots.length === 0 ? (
        <div className='empty-state'>
          <p>
            {t(
              'Приёмов пищи пока нет. Создайте первое меню или добавьте блюдо вручную.',
              'No meal slots yet. Generate a menu or add a dish manually.'
            )}
          </p>
          <div
            className='empty-actions'
            style={{
              display: 'flex',
              gap: 10,
              flexWrap: 'wrap',
              justifyContent: 'center',
              marginTop: 13,
            }}
          >
            <button type='button' className='primary full' onClick={askAIMenu}>
              {t('Сгенерировать меню', 'Generate menu')}
            </button>
            <button
              type='button'
              className='secondary full'
              onClick={() => {
                const el = document.querySelector('.form-card');
                if (el) el.scrollIntoView({ behavior: 'smooth' });
              }}
            >
              {t('Добавить своё блюдо', 'Add your own dish')}
            </button>
          </div>
        </div>
      ) : (
        <section className='meal-plan'>
          {slots.map((slot) => {
            const slotId = slot.ID || slot.id || slot.slot_id;
            const entries = entriesBySlot[slot.slot_name || slotId] || [];
            const eatenCount = entries.filter((entry) => entry.eaten).length;
            const isEditing = editingSlot === slotId;
            const showTimeInput = isEditing && canEdit;
            return (
              <article
                className={`meal meal-slot ${slot.is_active === false ? 'inactive' : ''}`}
                key={slotId}
                data-slot={slotId}
              >
                <div className='meal-row'>
                  <div className='meal-icon'>
                    <i className={`fas ${slotIcon(slot.slot_name)}`} />
                  </div>
                  <div className='meal-info'>
                    <strong>{slotLabel(slot.slot_name, t)}</strong>
                    <small>
                      {entries.length === 0
                        ? t('не выбрано', 'not chosen')
                        : `${eatenCount}/${entries.length} ${t('съедено', 'eaten')}`}
                    </small>
                  </div>
                  <div className='meal-time'>
                    {showTimeInput ? (
                      <input
                        type='time'
                        value={slotTimeInput}
                        onChange={(e) => handleSlotTimeChange(slotId, e)}
                        onBlur={() => saveSlotTime(slotId)}
                      />
                    ) : (
                      <>
                        {slot.slot_time || t('время не задано', 'time not set')}
                        {canEdit && (
                          <button
                            type='button'
                            className='edit-time'
                            onClick={() => {
                              setSlotTimeInput(slot.slot_time || '');
                              setEditingSlot(slotId);
                            }}
                          >
                            {t('Изменить время', 'Edit time')}
                          </button>
                        )}
                      </>
                    )}
                  </div>
                  {canEdit && (
                    <>
                      <button
                        type='button'
                        className='toggle-active'
                        aria-pressed={Boolean(slot.is_active)}
                        onClick={() => toggleSlotActive(slot)}
                      >
                        {slot.is_active
                          ? t('Активно', 'Active')
                          : t('Не активно', 'Inactive')}
                      </button>
                      <button
                        type='button'
                        className='delete-slot'
                        aria-label={t('Удалить приём пищи', 'Delete meal slot')}
                        onClick={() => deleteSlot(slotId)}
                      >
                        <i className='fas fa-trash' />
                      </button>
                    </>
                  )}
                  <button
                    type='button'
                    className='change'
                    onClick={() => openPicker(slotId, 'replace')}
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
                            {entry.calories || 0} {t('ккал', 'kcal')}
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
                  onClick={() => openPicker(slotId, 'add')}
                >
                  <i className='fas fa-plus' />{' '}
                  {t('Добавить блюдо', 'Add dish')}
                </button>
              </article>
            );
          })}
        </section>
      )}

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
          maxLength='100'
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
          maxLength='8'
          value={dishForm.kcal}
          onChange={updateDishField('kcal')}
          placeholder='420'
        />
        <div className='form-row'>
          <div className='field'>
            <label htmlFor='customProtein'>
              {t('Белки на 100 г', 'Protein per 100 g')}
            </label>
            <input
              id='customProtein'
              type='number'
              inputMode='numeric'
              min='0'
              maxLength='6'
              value={dishForm.protein}
              onChange={updateDishField('protein')}
              placeholder='30'
            />
          </div>
          <div className='field'>
            <label htmlFor='customFat'>
              {t('Жиры на 100 г', 'Fat per 100 g')}
            </label>
            <input
              id='customFat'
              type='number'
              inputMode='numeric'
              min='0'
              maxLength='6'
              value={dishForm.fat}
              onChange={updateDishField('fat')}
              placeholder='18'
            />
          </div>
          <div className='field'>
            <label htmlFor='customCarbs'>
              {t('Углеводы на 100 г', 'Carbs per 100 g')}
            </label>
            <input
              id='customCarbs'
              type='number'
              inputMode='numeric'
              min='0'
              maxLength='6'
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
                  {slotLabel(selectedMealSlot, t).toUpperCase()}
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
              <label htmlFor='portionGrams'>
                {t('Порция, г', 'Portion, g')}
              </label>
              <input
                id='portionGrams'
                type='number'
                inputMode='numeric'
                min='1'
                maxLength='6'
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
