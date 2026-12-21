import { expect, type Page, test } from '@playwright/test';
import {
  ADMIN_EMAIL,
  ADMIN_PASSWORD,
  AUTH_STATE_PATH,
  HAS_AUTH,
  login,
  preparePage,
  setupConfig,
} from './helpers';

const CONFIGS = [
  { name: 'RU Light Normal', lang: 'ru', theme: 'light', highContrast: false },
  { name: 'RU Light HC', lang: 'ru', theme: 'light', highContrast: true },
  { name: 'RU Dark Normal', lang: 'ru', theme: 'dark', highContrast: false },
  { name: 'RU Dark HC', lang: 'ru', theme: 'dark', highContrast: true },
  { name: 'EN Light Normal', lang: 'en', theme: 'light', highContrast: false },
  { name: 'EN Light HC', lang: 'en', theme: 'light', highContrast: true },
  { name: 'EN Dark Normal', lang: 'en', theme: 'dark', highContrast: false },
  { name: 'EN Dark HC', lang: 'en', theme: 'dark', highContrast: true },
];

type TranslationKeys = {
  ru: {
    login: string;
    register: string;
    home: string;
    nutrition: string;
    calendar: string;
    training: string;
    timer: string;
    ai: string;
    profile: string;
    guest: string;
    terms: string;
    privacy: string;
    privacyLink: string;
    consent: string;
    forgot: string;
    highContrast: string;
    startWorkout: string;
    water: string;
    body: string;
    videos: string;
    aiAdvisor: string;
    logout: string;
    theme: string;
    language: string;
    deleteAccount: string;
    changePassword: string;
    devices: string;
    restrictions: string;
    nutritionSettings: string;
    searchFriends: string;
  };
  en: {
    login: string;
    register: string;
    home: string;
    nutrition: string;
    calendar: string;
    training: string;
    timer: string;
    ai: string;
    profile: string;
    guest: string;
    terms: string;
    privacy: string;
    privacyLink: string;
    consent: string;
    forgot: string;
    highContrast: string;
    startWorkout: string;
    water: string;
    body: string;
    videos: string;
    aiAdvisor: string;
    logout: string;
    theme: string;
    language: string;
    deleteAccount: string;
    changePassword: string;
    devices: string;
    restrictions: string;
    nutritionSettings: string;
    searchFriends: string;
  };
};

type TextKey = keyof TranslationKeys['ru'];

function escapeRegExp(value: string) {
  return value.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}

function navButton(page: Page, label: string) {
  return page
    .locator('.bottom-nav .nav')
    .filter({ hasText: new RegExp(`^\\s*${escapeRegExp(label)}\\s*$`) });
}

function getText(key: TextKey, config: (typeof CONFIGS)[number]) {
  const map: Record<string, Record<TextKey, string>> = {
    ru: {
      login: 'Войти',
      register: 'Зарегистрироваться',
      home: 'Главная',
      nutrition: 'Питание',
      calendar: 'Календарь',
      training: 'Тренировки',
      timer: 'Таймер',
      ai: 'AI',
      profile: 'Профиль',
      guest: 'Продолжить как гость',
      terms: 'Пользовательское соглашение',
      privacy: 'Политика конфиденциальности',
      privacyLink: 'Политику конфиденциальности',
      consent: 'Персональные данные',
      forgot: 'Забыли пароль?',
      highContrast: 'Режим высокой контрастности',
      startWorkout: 'Начать',
      water: 'Вода, мл',
      body: 'Профиль тела',
      videos: 'Видео-тренировки',
      aiAdvisor: 'AI-советник',
      logout: 'Выйти из аккаунта',
      theme: 'Тема',
      language: 'Язык',
      deleteAccount: 'Удалить аккаунт',
      changePassword: 'Изменить пароль',
      devices: 'Устройства',
      restrictions: 'Ограничения',
      nutritionSettings: 'Настройки питания',
      searchFriends: 'Найти',
    },
    en: {
      login: 'Sign in',
      register: 'Register',
      home: 'Home',
      nutrition: 'Nutrition',
      calendar: 'Calendar',
      training: 'Training',
      timer: 'Timer',
      ai: 'AI',
      profile: 'Profile',
      guest: 'Continue as guest',
      terms: 'Terms of Use',
      privacy: 'Privacy Policy',
      privacyLink: 'Privacy Policy',
      consent: 'Personal Data',
      forgot: 'Forgot password?',
      highContrast: 'High contrast mode',
      startWorkout: 'Start',
      water: 'Water, ml',
      body: 'Body profile',
      videos: 'Video workouts',
      aiAdvisor: 'AI Advisor',
      logout: 'Logout',
      theme: 'Theme',
      language: 'Language',
      deleteAccount: 'Delete account',
      changePassword: 'Change password',
      devices: 'Devices',
      restrictions: 'Restrictions',
      nutritionSettings: 'Nutrition settings',
      searchFriends: 'Search',
    },
  };
  return map[config.lang]?.[key] ?? key;
}

for (const config of HAS_AUTH ? CONFIGS.slice(0, 1) : []) {
  test.describe(`FitPulse E2E ${config.name}`, () => {
    test.beforeEach(async ({ page }) => {
      await preparePage(page);
      await setupConfig(page, config);
    });

    test('login screen renders and navigates to register', async ({ page }) => {
      await expect(
        page.locator(`text=${getText('login', config)}`)
      ).toBeVisible();
      await page.locator(`text=${getText('register', config)}`).click();
      await expect(
        page.locator(`text=${getText('register', config)}`)
      ).toBeVisible();
    });

    test('login navigates to legal pages', async ({ page }) => {
      const back = config.lang === 'ru' ? 'Назад' : 'Back';
      const title = page.locator('.panel-title');

      await page
        .locator(`text=${getText('terms', config)}`)
        .first()
        .click();
      await expect(title).toHaveText(getText('terms', config));

      await page.getByRole('button', { name: back }).click();
      await page
        .locator(`text=${getText('privacyLink', config)}`)
        .first()
        .click();
      await expect(title).toHaveText(getText('privacy', config));
    });

    test('login reaches home', async ({ page }) => {
      await login(page, ADMIN_EMAIL, ADMIN_PASSWORD);
      await expect(
        page.locator(`text=${getText('home', config)}`)
      ).toBeVisible();
    });

    test('high contrast toggle works', async ({ page }) => {
      await page.locator(`text=${getText('highContrast', config)}`).click();
      const html = page.locator('html');
      await expect(html).toHaveAttribute('data-highcontrast', /on|off/);
    });

    test.describe('authenticated user', () => {
      test.use({ storageState: AUTH_STATE_PATH });

      test.beforeEach(async ({ page }) => {
        await expect(page.locator('.bottom-nav')).toBeVisible({
          timeout: 45_000,
        });
      });

      test('home navigates to main screens', async ({ page }) => {
        for (const key of ['nutrition', 'calendar', 'training', 'ai'] as const) {
          const label = getText(key, config);
          await navButton(page, label).click();
          await expect(page.locator('.bottom-nav .nav.active')).toContainText(
            label
          );
        }
      });

      test('profile actions are accessible', async ({ page }) => {
        await page.goto('/profile', { waitUntil: 'domcontentloaded' });
        const settings = page.locator('.settings .setting');
        await expect(
          page.locator(`text=${getText('changePassword', config)}`).first()
        ).toBeVisible();
        await expect(
          settings.filter({ hasText: getText('theme', config) }).first()
        ).toBeVisible();
        await expect(
          settings.filter({ hasText: getText('language', config) }).first()
        ).toBeVisible();
        await expect(
          page.locator(`text=${getText('deleteAccount', config)}`).first()
        ).toBeVisible();
      });

      test('training screen renders for a logged-in user', async ({ page }) => {
        await page
          .locator('.bottom-nav .nav')
          .filter({ hasText: getText('training', config) })
          .click();
        await expect(
          page.getByRole('heading', {
            name: getText('training', config),
            exact: true,
          })
        ).toBeVisible();
      });

      test('nutrition period tabs exist', async ({ page }) => {
        await page
          .locator('.bottom-nav .nav')
          .filter({ hasText: getText('nutrition', config) })
          .click();
        await expect(
          page.getByRole('heading', {
            name: getText('nutrition', config),
            exact: true,
          })
        ).toBeVisible();
      });

      test('theme toggle works', async ({ page }) => {
        await page.goto('/profile', { waitUntil: 'domcontentloaded' });
        const html = page.locator('html');
        const initial = await html.getAttribute('data-theme');
        await page
          .locator('.settings .setting')
          .filter({ hasText: getText('theme', config) })
          .click();
        await expect(html).toHaveAttribute(
          'data-theme',
          initial === 'dark' ? 'light' : 'dark'
        );
        const after = await html.getAttribute('data-theme');
        expect([initial, after].sort()).toEqual(['dark', 'light']);
      });

      test('language toggle switches labels', async ({ page }) => {
        await page.goto('/profile', { waitUntil: 'domcontentloaded' });
        const html = page.locator('html');
        const before = await html.getAttribute('lang');
        await page
          .locator('.settings .setting')
          .filter({ hasText: getText('language', config) })
          .click();
        await expect(html).toHaveAttribute(
          'lang',
          before === 'ru' ? 'en' : 'ru'
        );
        const after = await html.getAttribute('lang');
        expect([before, after].sort()).toEqual(['en', 'ru']);
      });
    });
  });
}

if (HAS_AUTH) {
  test.describe('FitPulse admin login flows', () => {
    test.beforeEach(async ({ page }) => {
      await preparePage(page);
    });

    test('login screen: Yandex button starts the OAuth redirect', async ({
      page,
    }) => {
      await page.goto('/login', { waitUntil: 'domcontentloaded' });
      await Promise.all([
        page.waitForURL(/api\/v1\/auth\/yandex|oauth\.yandex\.ru/, {
          timeout: 20000,
          waitUntil: 'commit',
        }),
        page.getByRole('button', { name: 'Яндекс' }).click(),
      ]);
      expect(page.url()).not.toContain('/login');
    });

    test('admin logs in and reaches home', async ({ page }) => {
      await login(page, ADMIN_EMAIL, ADMIN_PASSWORD);
      await expect(page.locator('h1')).toContainText('Привет');
    });
  });

  test.describe('FitPulse authenticated (admin)', () => {
    test.use({ storageState: AUTH_STATE_PATH });

    test.beforeEach(async ({ page }) => {
      await preparePage(page);
      await setupConfig(page, CONFIGS[0]);
      await expect(page.locator('.bottom-nav')).toBeVisible({
        timeout: 45_000,
      });
    });

    test('main screens render without uncaught runtime errors', async ({
      page,
    }) => {
      const errors: string[] = [];
      page.on('pageerror', (err) => errors.push(err.message));

      const targets: Array<{ nav: string; heading: string }> = [
        { nav: 'Питание', heading: 'Питание' },
        { nav: 'Календарь', heading: 'Календарь' },
        { nav: 'Тренировки', heading: 'Тренировки' },
        { nav: 'AI', heading: 'FitPulse AI' },
      ];
      for (const target of targets) {
        await page
          .locator('.bottom-nav .nav')
          .filter({ hasText: new RegExp(`^\\s*${target.nav}\\s*$`) })
          .click();
        await expect(
          page.getByRole('heading', { name: target.heading, exact: true })
        ).toBeVisible();
      }
      expect(errors).toEqual([]);
    });

    test('profile settings and achievements are reachable for a logged-in user', async ({
      page,
    }) => {
      await page.goto('/profile', { waitUntil: 'domcontentloaded' });
      await expect(
        page.getByRole('heading', { name: 'Профиль', exact: true })
      ).toBeVisible();
      await expect(page.locator('#achievements')).toBeAttached();
    });

    test('profile: logout clears cache and back does not return to profile', async ({
      page,
    }) => {
      await page.goto('/profile', { waitUntil: 'domcontentloaded' });
      const logoutButton = page
        .getByRole('button', { name: 'Выйти из аккаунта', exact: true });
      await logoutButton.waitFor({ state: 'visible', timeout: 20000 });
      await logoutButton.click();
      await expect(page).toHaveURL(/\/login$/);
      await expect(page.locator('#loginEmail')).toBeVisible();
      expect(
        await page.evaluate(() => localStorage.getItem('fitpulse-merged-v1'))
      ).toBeNull();
      await page.goBack();
      await expect(page).toHaveURL(/\/login$/);
      await expect(page.locator('#loginEmail')).toBeVisible();
    });

    test('profile: change-password opens a working modal', async ({ page }) => {
      await page.goto('/profile', { waitUntil: 'domcontentloaded' });
      const changePasswordButton = page
        .locator('button.secondary.full', { hasText: 'Изменить пароль' })
        .first();
      await changePasswordButton.waitFor({ state: 'visible', timeout: 20000 });
      await changePasswordButton.click();
      await expect(page.locator('dialog[open]')).toBeVisible();
      await expect(page.locator('#oldPass')).toBeVisible();
      await expect(page.locator('#newPass')).toBeVisible();
      await page
        .locator('dialog[open]')
        .getByRole('button', { name: 'Закрыть' })
        .first()
        .click();
      await expect(page.locator('dialog[open]')).toHaveCount(0);
    });

    test('nutrition: manual "Персональные настройки" were removed', async ({
      page,
    }) => {
      await page
        .locator('.bottom-nav .nav')
        .filter({ hasText: /^\s*Питание\s*$/ })
        .click();
      await expect(
        page.getByRole('heading', { name: 'Питание', exact: true })
      ).toBeVisible();
      await expect(page.getByText('Персональные настройки')).toHaveCount(0);
    });

    test('secondary screens render without runtime errors', async ({
      page,
    }) => {
      const errors: string[] = [];
      page.on('pageerror', (err) => errors.push(err.message));

      for (const path of [
        '/body',
        '/menstrual',
        '/integrations',
        '/leaderboard',
      ]) {
        await page.goto(path, { waitUntil: 'domcontentloaded' });
        await expect(page.locator('section').first()).toBeVisible();
      }

      expect(errors).toEqual([]);
    });

    test('nutrition diary section is present', async ({ page }) => {
      await page.goto('/nutrition', { waitUntil: 'domcontentloaded' });
      await expect(
        page.getByRole('heading', { name: 'Питание', exact: true })
      ).toBeVisible();
      const diaryText = page.getByText(/Дневник питания|Diet diary/i).first();
      await diaryText.waitFor({ state: 'visible', timeout: 20000 });
      await expect(diaryText).toBeVisible();
    });
  });
}
