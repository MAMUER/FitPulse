export const QUESTIONS = [
  // ============================================================================
  // СЕКЦИЯ 1: ЗДОРОВЬЕ
  // ============================================================================
  {
    section: ['Здоровье', 'Health'],
    title: ['Аллергии', 'Allergies'],
    key: 'allergies',
    multi: true,
    options: [
      ['Арахис', 'Peanut'],
      ['Орехи (фундук, миндаль, грецкий)', 'Tree nuts'],
      ['Молоко', 'Milk'],
      ['Яйца', 'Eggs'],
      ['Глютен', 'Gluten'],
      ['Морепродукты', 'Seafood'],
      ['Рыба', 'Fish'],
      ['Соя', 'Soy'],
      ['Клубника', 'Strawberry'],
      ['Цитрусовые', 'Citrus'],
      ['Мёд', 'Honey'],
      ['Сельдерий', 'Celery'],
      ['Горчица', 'Mustard'],
      ['Семена подсолнуха', 'Sunflower seeds'],
      ['Нет аллергий', 'No allergies'],
    ],
  },
  {
    title: ['Ограничения по здоровью', 'Health restrictions'],
    key: 'restrictions',
    multi: true,
    options: [
      ['Диабет', 'Diabetes'],
      ['Гипертония', 'Hypertension'],
      ['Сердечные заболевания', 'Heart conditions'],
      ['Почечные заболевания', 'Kidney conditions'],
      ['Печёночные заболевания', 'Liver conditions'],
      ['Ортопедические ограничения', 'Orthopedic conditions'],
      ['Беременность', 'Pregnancy'],
      ['Астма', 'Asthma'],
      ['Эпилепсия', 'Epilepsy'],
      ['Остеопороз', 'Osteoporosis'],
      ['Перенесённая операция', 'Recent surgery'],
      ['Нет ограничений', 'No restrictions'],
    ],
  },

  // ============================================================================
  // СЕКЦИЯ 2: ЦЕЛИ И АКТИВНОСТЬ
  // ============================================================================
  {
    section: ['Цели и активность', 'Goals & Activity'],
    title: ['Цели занятий', 'Fitness goals'],
    key: 'goals',
    multi: false,
    options: [
      ['Похудеть', 'Lose weight'],
      ['Набрать мышечную массу', 'Build muscle'],
      ['Поддерживать форму', 'Stay fit'],
      ['Повысить выносливость', 'Improve endurance'],
      ['Улучшить здоровье', 'Improve health'],
      ['Снизить стресс', 'Reduce stress'],
    ],
  },
  {
    title: ['Уровень активности', 'Activity level'],
    key: 'activity',
    options: [
      ['Сидячий', 'Sedentary'],
      ['Лёгкий (1--2 раза/нед)', 'Light (1--2 times/week)'],
      ['Средний (3--4 раза/нед)', 'Moderate (3--4 times/week)'],
      ['Высокий (5--6 раз/нед)', 'High (5--6 times/week)'],
      ['Профессиональный спорт', 'Professional sports'],
    ],
  },

  // ============================================================================
  // СЕКЦИЯ 3: ОБРАЗ ЖИЗНИ
  // ============================================================================
  {
    section: ['Образ жизни', 'Lifestyle'],
    title: ['Питание (тип диеты)', 'Diet preference'],
    key: 'diet',
    options: [
      ['Обычное', 'Regular'],
      ['Вегетарианское', 'Vegetarian'],
      ['Веганское', 'Vegan'],
      ['Кето', 'Keto'],
      ['Безглютеновое', 'Gluten-free'],
      ['Средиземноморское', 'Mediterranean'],
    ],
  },
  {
    title: ['Бюджет на продукты', 'Food budget'],
    key: 'foodBudget',
    options: [
      ['Эконом', 'Economy'],
      ['Обычный', 'Regular'],
      ['Средний+', 'Mid'],
      ['Премиум', 'Premium'],
    ],
  },
  {
    title: ['Предпочтения в еде', 'Food preferences'],
    key: 'foodPreferences',
    multi: true,
    options: [
      ['Люблю курицу', 'Like chicken'],
      ['Люблю рыбу', 'Like fish'],
      ['Люблю яйца', 'Like eggs'],
      ['Люблю овощи', 'Like vegetables'],
      ['Люблю фрукты', 'Like fruits'],
      ['Не ем рыбу', 'Dislike fish'],
      ['Не ем мясо', 'Dislike meat'],
      ['Не ем молочное', 'Dislike dairy'],
      ['Не ем яйца', 'Dislike eggs'],
    ],
  },
  {
    title: ['Сон (часов)', 'Sleep (hours)'],
    key: 'sleepHours',
    options: [
      ['Менее 6 ч', 'Under 6 hours'],
      ['6--7 ч', '6--7 hours'],
      ['7--8 ч', '7--8 hours'],
      ['8--9 ч', '8--9 hours'],
      ['Более 9 ч', 'Over 9 hours'],
    ],
  },
  {
    title: ['Питьевой режим', 'Water intake'],
    key: 'waterIntake',
    options: [
      ['Менее 1 л', 'Under 1 L'],
      ['1--1.5 л', '1--1.5 L'],
      ['1.5--2 л', '1.5--2 L'],
      ['Более 2 л', 'Over 2 L'],
    ],
  },

  // ============================================================================
  // СЕКЦИЯ 4: ТРЕНИРОВОЧНАЯ НАСТРОЙКА
  // ============================================================================
  {
    section: ['Тренировки', 'Training'],
    title: ['Место занятий', 'Training location'],
    key: 'trainingLocation',
    multi: true,
    options: [
      ['Дома', 'Home'],
      ['В тренажёрном зале', 'Gym'],
      ['На улице', 'Street'],
      ['В бассейне', 'Pool'],
    ],
  },
  {
    title: ['Спортивный инвентарь', 'Equipment inventory'],
    key: 'equipmentInventory',
    multi: true,
    options: [
      ['Нет инвентаря', 'None'],
      ['Гантели 2–5 кг', 'Dumbbells 2–5 kg'],
      ['Гантели 5–10 кг', 'Dumbbells 5–10 kg'],
      ['Гантели 10+ кг', 'Dumbbells 10+ kg'],
      ['Штанга с блинами', 'Barbell with plates'],
      ['Эспандеры/ленты', 'Resistance bands'],
      ['Турник', 'Pull-up bar'],
      ['Скакалка', 'Jump rope'],
      ['Коврик', 'Mat'],
      ['Гири', 'Kettlebell'],
      ['Беговая дорожка', 'Treadmill'],
      ['Велотренажёр', 'Stationary bike'],
      ['Фитбол', 'Stability ball'],
      ['TRX / подвесные ремни', 'TRX / suspension trainer'],
      ['Доступ к бассейну', 'Pool access'],
    ],
  },
  {
    title: ['Предпочтения по тренировкам', 'Preferred workouts'],
    key: 'preferredWorkouts',
    multi: true,
    options: [
      ['Силовые', 'Strength training'],
      ['Кардио', 'Cardio'],
      ['Йога', 'Yoga'],
      ['Пилатес', 'Pilates'],
      ['Плавание', 'Swimming'],
      ['Бег', 'Running'],
      ['Функциональные', 'Functional training'],
    ],
  },
  {
    title: ['Дни тренировок в неделю', 'Training days per week'],
    key: 'trainingDays',
    options: [
      ['1--2 дня', '1--2 days'],
      ['3 дня', '3 days'],
      ['4 дня', '4 days'],
      ['5 дней', '5 days'],
      ['6--7 дней', '6--7 days'],
    ],
  },
  {
    title: ['Время на тренировку в день', 'Training hours per day'],
    key: 'trainingHoursPerDay',
    options: [
      ['30 мин', '30 min'],
      ['45 мин', '45 min'],
      ['60 мин', '60 min'],
      ['90 мин', '90 min'],
    ],
  },

  // ============================================================================
  // СЕКЦИЯ 5: ЕЖЕДНЕВНЫЕ ПРОЦЕДУРЫ
  // ============================================================================
  {
    section: ['Ежедневные процедуры', 'Daily procedures'],
    title: ['Закаливание (холодное обтирание/душ)', 'Hardening (cold exposure)'],
    key: 'hardeningEnabled',
    options: [
      ['Да, хочу закаляться', 'Yes'],
      ['Нет', 'No'],
    ],
  },
  {
    title: ['Уровень закаливания', 'Hardening level'],
    key: 'hardeningLevel',
    options: [
      ['Начинающий', 'Beginner'],
      ['Продолжающий', 'Intermediate'],
      ['Продвинутый', 'Advanced'],
    ],
  },
  {
    title: ['Начальная температура воды', 'Hardening start temperature'],
    key: 'hardeningStartTemp',
    options: [
      ['Теплая', 'Warm'],
      ['Прохладная', 'Cool'],
      ['Холодная', 'Cold'],
    ],
  },
  {
    title: ['Утренняя зарядка', 'Morning exercise'],
    key: 'morningExerciseEnabled',
    options: [
      ['Да, хочу зарядку', 'Yes'],
      ['Нет', 'No'],
    ],
  },
  {
    title: ['Длительность зарядки', 'Morning exercise duration'],
    key: 'morningExerciseDuration',
    options: [
      ['5 мин', '5 min'],
      ['10 мин', '10 min'],
      ['15 мин', '15 min'],
    ],
  },
  {
    title: ['Фокус зарядки', 'Morning exercise focus'],
    key: 'morningExerciseFocus',
    options: [
      ['Весь организм', 'Full body'],
      ['Суставы и подвижность', 'Joint mobility'],
      ['Растяжка', 'Stretching'],
    ],
  },

  // ============================================================================
  // СЕКЦИЯ 6: ПРОГРАММА
  // ============================================================================
  {
    section: ['Программа', 'Program'],
    title: ['Тип программы', 'Program type'],
    key: 'programType',
    options: [
      ['На неделю', 'Week'],
      ['На месяц', 'Month'],
      ['Не генерировать сейчас', 'None'],
    ],
  },
];
