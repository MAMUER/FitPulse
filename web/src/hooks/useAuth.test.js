import { act, renderHook } from '@testing-library/react';
import { createElement } from 'react';
import { MemoryRouter, useLocation } from 'react-router-dom';
import {
  afterEach,
  beforeEach,
  describe,
  expect,
  it,
  vi,
} from 'vitest';
import * as api from '../services/api';
import { useAuth } from './useAuth';

vi.mock('../services/api', () => ({
  login: vi.fn(),
  logout: vi.fn(),
  register: vi.fn(),
  submitResetEmail: vi.fn(),
  submitResetCode: vi.fn(),
  submitNewPassword: vi.fn(),
  socialLogin: vi.fn(),
  createCriticalSession: vi.fn(),
  confirmEmail: vi.fn(),
  setup2FA: vi.fn(),
  confirm2FA: vi.fn(),
  verify2FA: vi.fn(),
  disable2FA: vi.fn(),
  load2FAStatus: vi.fn(),
}));

const INPUT_IDS = [
  'loginEmail',
  'loginPassword',
  'regName',
  'regEmail',
  'regPassword',
  'regConfirm',
  'regConsent',
  'regConsentSpecial',
  'resetEmail',
  'resetCode',
  'newPassword',
  'newPasswordConfirm',
];

const state = { profile: { name: 'Имя' }, resetEmail: 'user@example.com' };

function Wrapper({ children }) {
  return createElement(MemoryRouter, { initialEntries: ['/login'] }, children);
}

let update;
let notify;
let onLogout;
let result;

function setValue(id, value) {
  const el = document.getElementById(id);
  if (el) el.value = value;
}

function setChecked(id, checked) {
  const el = document.getElementById(id);
  if (el) el.checked = checked;
}

beforeEach(() => {
  vi.resetAllMocks();
  api.createCriticalSession.mockResolvedValue('crit-1');
  window.location.href = '';
  update = vi.fn();
  notify = vi.fn();
  onLogout = vi.fn();
  for (const id of INPUT_IDS) {
    const el = document.createElement('input');
    el.id = id;
    document.body.appendChild(el);
  }
  result = renderHook(
    () => ({
      ...useAuth({ state, update, notify, onLogout }),
      location: useLocation(),
    }),
    { wrapper: Wrapper }
  ).result;
});

afterEach(() => {
  for (const id of INPUT_IDS) {
    document.getElementById(id)?.remove();
  }
});

describe('useAuth', () => {
  it('returns all auth callbacks', () => {
    expect(
      Object.keys(result.current).filter((key) => key !== 'location')
    ).toEqual([
      'doLogin',
      'logout',
      'doRegister',
      'forgotPassword',
      'submitResetEmail',
      'submitResetCode',
      'submitNewPassword',
      'continueAsGuest',
      'socialLogin',
      'confirmEmail',
      'setup2FA',
      'confirm2FA',
      'verify2FA',
      'disable2FA',
      'load2FAStatus',
    ]);
  });

  it('doLogin notifies when fields are empty', async () => {
    await act(async () => {
      await result.current.doLogin();
    });
    expect(notify).toHaveBeenCalledWith('Неверный email или пароль');
    expect(api.login).not.toHaveBeenCalled();
  });

  it('doLogin logs in and navigates home', async () => {
    setValue('loginEmail', ' user@example.com ');
    setValue('loginPassword', ' secret ');
    api.login.mockResolvedValue({ status: 'ok' });
    await act(async () => {
      await result.current.doLogin();
    });
    expect(api.login).toHaveBeenCalledWith('user@example.com', 'secret');
    expect(update).toHaveBeenCalledWith({
      profile: {
        ...state.profile,
        email: 'user@example.com',
        password: 'secret',
      },
      registered: true,
      guest: false,
      authenticated: true,
      screen: 'home',
    });
    expect(result.current.location.pathname).toBe('/home');
  });

  it('doLogin notifies when credentials are rejected', async () => {
    setValue('loginEmail', 'user@example.com');
    setValue('loginPassword', 'secret');
    api.login.mockResolvedValue({ status: 'error' });
    await act(async () => {
      await result.current.doLogin();
    });
    expect(update).not.toHaveBeenCalled();
    expect(notify).toHaveBeenCalledWith('Неверный email или пароль');
  });

  it('doLogin notifies on api failure', async () => {
    setValue('loginEmail', 'user@example.com');
    setValue('loginPassword', 'secret');
    api.login.mockRejectedValue(new Error('network'));
    await act(async () => {
      await result.current.doLogin();
    });
    expect(notify).toHaveBeenCalledWith('Неверный email или пароль');
  });

  it('logout resets state, clears cache and navigates to login', async () => {
    localStorage.setItem('fitpulse-merged-v1', '{"profileName":"Test"}');
    localStorage.setItem('extra-key', 'value');
    sessionStorage.setItem('session-key', 'value');
    await act(async () => {
      await result.current.logout();
    });
    expect(api.logout).toHaveBeenCalled();
    expect(onLogout).toHaveBeenCalledTimes(1);
    expect(localStorage.getItem('fitpulse-merged-v1')).toBeNull();
    expect(localStorage.getItem('extra-key')).toBeNull();
    expect(sessionStorage.getItem('session-key')).toBeNull();
    expect(update).toHaveBeenCalledWith({
      registered: false,
      guest: false,
      authenticated: false,
      profileLoaded: true,
      screen: 'login',
    });
    expect(result.current.location.pathname).toBe('/login');
  });

  it('logout clears cache even when the backend request fails', async () => {
    api.logout.mockRejectedValue(new Error('network down'));
    localStorage.setItem('fitpulse-merged-v1', '{"profileName":"Test"}');
    await act(async () => {
      await result.current.logout();
    });
    expect(localStorage.getItem('fitpulse-merged-v1')).toBeNull();
    expect(update).toHaveBeenCalledWith({
      registered: false,
      guest: false,
      authenticated: false,
      profileLoaded: true,
      screen: 'login',
    });
    expect(result.current.location.pathname).toBe('/login');
  });

  it('doRegister notifies when fields are empty', async () => {
    setValue('regEmail', '');
    setValue('regPassword', '');
    setValue('regConfirm', '');
    await act(async () => {
      await result.current.doRegister();
    });
    expect(notify).toHaveBeenCalledWith('Заполните все поля');
    expect(api.register).not.toHaveBeenCalled();
  });

  it('doRegister notifies when email is invalid', async () => {
    setValue('regEmail', 'invalid');
    setValue('regPassword', 'secret123');
    setValue('regConfirm', 'secret123');
    await act(async () => {
      await result.current.doRegister();
    });
    expect(notify).toHaveBeenCalledWith('Введите корректный email');
    expect(api.register).not.toHaveBeenCalled();
  });

  it('doRegister notifies when passwords do not match', async () => {
    setValue('regEmail', 'user@example.com');
    setValue('regPassword', 'secret123');
    setValue('regConfirm', 'different123');
    await act(async () => {
      await result.current.doRegister();
    });
    expect(notify).toHaveBeenCalledWith('Пароли не совпадают');
    expect(api.register).not.toHaveBeenCalled();
  });

  it('doRegister notifies when password is too short', async () => {
    setValue('regEmail', 'user@example.com');
    setValue('regPassword', '123');
    setValue('regConfirm', '123');
    await act(async () => {
      await result.current.doRegister();
    });
    expect(notify).toHaveBeenCalledWith('Пароль должен содержать минимум 6 символов');
    expect(api.register).not.toHaveBeenCalled();
  });

  it('doRegister notifies when name contains profanity', async () => {
    setValue('regName', 'хуй');
    setValue('regEmail', 'user@example.com');
    setValue('regPassword', 'secret123');
    setValue('regConfirm', 'secret123');
    await act(async () => {
      await result.current.doRegister();
    });
    expect(notify).toHaveBeenCalledWith('Имя содержит недопустимые слова');
    expect(api.register).not.toHaveBeenCalled();
  });

  it('doRegister notifies when special consent is missing', async () => {
    setValue('regEmail', 'user@example.com');
    setValue('regPassword', 'secret123');
    setValue('regConfirm', 'secret123');
    setChecked('regConsent', true);
    await act(async () => {
      await result.current.doRegister();
    });
    expect(notify).toHaveBeenCalledWith('Подтвердите согласие на обработку специальных категорий данных.');
    expect(api.register).not.toHaveBeenCalled();
  });

  it('doRegister notifies when main consent is missing', async () => {
    setValue('regEmail', 'user@example.com');
    setValue('regPassword', 'secret123');
    setValue('regConfirm', 'secret123');
    setValue('regName', 'Test');
    await act(async () => {
      await result.current.doRegister();
    });
    expect(notify).toHaveBeenCalledWith('Подтвердите согласие с документами.');
    expect(api.register).not.toHaveBeenCalled();
  });

  it('doRegister notifies on generic registration error', async () => {
    setValue('regEmail', 'user@example.com');
    setValue('regPassword', 'secret123');
    setValue('regConfirm', 'secret123');
    setValue('regName', 'Test');
    setChecked('regConsent', true);
    setChecked('regConsentSpecial', true);
    api.register.mockResolvedValue({ status: 'error', message: 'Custom error' });
    await act(async () => {
      await result.current.doRegister();
    });
    expect(notify).toHaveBeenCalledWith('Custom error');
  });

  it('doRegister notifies when user already exists', async () => {
    setValue('regEmail', 'user@example.com');
    setValue('regPassword', 'secret123');
    setValue('regConfirm', 'secret123');
    setValue('regName', 'Test');
    setChecked('regConsent', true);
    setChecked('regConsentSpecial', true);
    api.register.mockResolvedValue({
      status: 'error',
      _raw: '{"message":"User already exists"}',
    });
    await act(async () => {
      await result.current.doRegister();
    });
    expect(notify).toHaveBeenCalledWith('Пользователь с такой почтой уже зарегистрирован');
  });

  it('doRegister notifies on api error', async () => {
    setValue('regEmail', 'user@example.com');
    setValue('regPassword', 'secret123');
    setValue('regConfirm', 'secret123');
    setValue('regName', 'Test');
    setChecked('regConsent', true);
    setChecked('regConsentSpecial', true);
    api.register.mockRejectedValue(new Error('Network error'));
    await act(async () => {
      await result.current.doRegister();
    });
    expect(notify).toHaveBeenCalledWith('Network error');
  });

  it('doRegister successfull registers and navigates to login', async () => {
    setValue('regEmail', 'user@example.com');
    setValue('regPassword', 'secret123');
    setValue('regConfirm', 'secret123');
    setValue('regName', 'Test');
    setChecked('regConsent', true);
    setChecked('regConsentSpecial', true);
    api.register.mockResolvedValue({ status: 'ok' });
    await act(async () => {
      await result.current.doRegister();
    });
    expect(api.register).toHaveBeenCalledWith(
      'user@example.com',
      'secret123',
      'Test'
    );
    expect(update).toHaveBeenCalledWith({
      guest: false,
      registrationData: {
        email: 'user@example.com',
        password: 'secret123',
        confirm: 'secret123',
        code: '',
      },
      profile: { ...state.profile, email: 'user@example.com' },
      screen: 'login',
    });
    expect(result.current.location.pathname).toBe('/login');
    expect(notify).toHaveBeenCalledWith(
      'Регистрация успешна. Проверьте email для подтверждения.'
    );
  });

  it('forgotPassword moves to reset step and navigates to /reset', async () => {
    await act(async () => {
      await result.current.forgotPassword();
    });
    expect(update).toHaveBeenCalledWith({ screen: 'reset', resetStep: 0 });
    expect(result.current.location.pathname).toBe('/reset');
  });

  it('submitResetEmail rejects invalid email', async () => {
    setValue('resetEmail', 'not-an-email');
    await act(async () => {
      await result.current.submitResetEmail();
    });
    expect(api.submitResetEmail).not.toHaveBeenCalled();
    expect(notify).toHaveBeenCalledWith('Введите корректный email');
  });

  it('submitResetEmail sends code and advances step', async () => {
    setValue('resetEmail', ' user@example.com ');
    api.submitResetEmail.mockResolvedValue({});
    await act(async () => {
      await result.current.submitResetEmail();
    });
    expect(api.submitResetEmail).toHaveBeenCalledWith('user@example.com');
    expect(update).toHaveBeenCalledWith({
      resetEmail: 'user@example.com',
      resetStep: 1,
    });
    expect(notify).toHaveBeenCalledWith('Код отправлен на email');
  });

  it('submitResetEmail notifies on failure', async () => {
    setValue('resetEmail', 'user@example.com');
    api.submitResetEmail.mockRejectedValue(new Error('boom'));
    await act(async () => {
      await result.current.submitResetEmail();
    });
    expect(notify).toHaveBeenCalledWith(
      'Не удалось отправить код. Проверьте, что email зарегистрирован.'
    );
  });

  it('submitResetCode rejects a non-6-digit code', () => {
    setValue('resetCode', '123');
    result.current.submitResetCode();
    expect(update).not.toHaveBeenCalled();
    expect(notify).toHaveBeenCalledWith('Код должен состоять из 6 цифр');
  });

  it('submitResetCode advances to password step', () => {
    setValue('resetCode', '123456');
    result.current.submitResetCode();
    expect(update).toHaveBeenCalledWith({ resetStep: 2 });
  });

  it('submitNewPassword validates length', async () => {
    setValue('newPassword', '123');
    setValue('newPasswordConfirm', '123');
    setValue('resetCode', '123456');
    await act(async () => {
      await result.current.submitNewPassword();
    });
    expect(api.submitNewPassword).not.toHaveBeenCalled();
    expect(notify).toHaveBeenCalledWith(
      'Пароль должен содержать минимум 6 символов'
    );
  });

  it('submitNewPassword uses empty strings when fields are missing', async () => {
    for (const id of ['newPassword', 'newPasswordConfirm']) {
      document.getElementById(id)?.remove();
    }
    await act(async () => {
      await result.current.submitNewPassword();
    });
    expect(api.submitNewPassword).not.toHaveBeenCalled();
    expect(notify).toHaveBeenCalledWith(
      'Пароль должен содержать минимум 6 символов'
    );
  });

  it('submitNewPassword validates confirmation', async () => {
    setValue('newPassword', 'secret123');
    setValue('newPasswordConfirm', 'other123');
    setValue('resetCode', '123456');
    await act(async () => {
      await result.current.submitNewPassword();
    });
    expect(notify).toHaveBeenCalledWith('Пароли не совпадают');
  });

  it('submitNewPassword saves new password', async () => {
    setValue('newPassword', 'secret123');
    setValue('newPasswordConfirm', 'secret123');
    setValue('resetCode', '123456');
    api.submitNewPassword.mockResolvedValue({});
    await act(async () => {
      await result.current.submitNewPassword();
    });
    expect(api.submitNewPassword).toHaveBeenCalledWith(
      'user@example.com',
      '123456',
      'secret123'
    );
    expect(update).toHaveBeenCalledWith({
      profile: { ...state.profile, password: 'secret123' },
      screen: 'login',
    });
    expect(notify).toHaveBeenCalledWith('Пароль изменён. Теперь можно войти.');
  });

  it('submitNewPassword notifies on failure', async () => {
    setValue('newPassword', 'secret123');
    setValue('newPasswordConfirm', 'secret123');
    setValue('resetCode', '123456');
    api.submitNewPassword.mockRejectedValue(new Error('boom'));
    await act(async () => {
      await result.current.submitNewPassword();
    });
    expect(notify).toHaveBeenCalledWith('Ошибка сброса пароля');
  });

  it('continueAsGuest redirects to login (guest mode removed)', () => {
    act(() => result.current.continueAsGuest());
    expect(result.current.location.pathname).toBe('/login');
  });

  it('socialLogin redirects to the yandex oauth endpoint', () => {
    const original = window.location;
    const assign = vi.fn();
    Object.defineProperty(window, 'location', {
      configurable: true,
      value: { assign },
    });
    api.socialLogin.mockReturnValue({ redirect: '/api/v1/auth/yandex' });

    result.current.socialLogin('yandex');

    expect(assign).toHaveBeenCalledWith('/api/v1/auth/yandex');
    expect(notify).not.toHaveBeenCalled();

    Object.defineProperty(window, 'location', {
      configurable: true,
      value: original,
    });
  });

  it('socialLogin notifies for other providers', () => {
    result.current.socialLogin('google');
    expect(notify).toHaveBeenCalledWith('Этот способ входа пока не настроен.');
  });

  it('socialLogin notifies when the backend returns no redirect', () => {
    api.socialLogin.mockReturnValue({});
    result.current.socialLogin('yandex');
    expect(notify).toHaveBeenCalledWith('Этот способ входа пока не настроен.');
  });

  it('socialLogin notifies when api.socialLogin throws', () => {
    api.socialLogin.mockImplementation(() => {
      throw new Error('provider unavailable');
    });
    result.current.socialLogin('yandex');
    expect(notify).toHaveBeenCalledWith('provider unavailable');
  });

  it('confirmEmail notifies on success', async () => {
    api.confirmEmail.mockResolvedValue({ status: 'ok' });
    await act(async () => {
      await result.current.confirmEmail('token');
    });
    expect(api.confirmEmail).toHaveBeenCalledWith('token');
    expect(notify).toHaveBeenCalledWith('Email подтверждён');
  });

  it('confirmEmail notifies with backend message', async () => {
    api.confirmEmail.mockResolvedValue({
      status: 'bad',
      message: 'Ссылка истекла',
    });
    await act(async () => {
      await result.current.confirmEmail('token');
    });
    expect(notify).toHaveBeenCalledWith('Ссылка истекла');
  });

  it('confirmEmail falls back to generic message', async () => {
    api.confirmEmail.mockResolvedValue({ status: 'bad' });
    await act(async () => {
      await result.current.confirmEmail('token');
    });
    expect(notify).toHaveBeenCalledWith('Ошибка подтверждения');
  });

  it('confirmEmail notifies on failure', async () => {
    api.confirmEmail.mockRejectedValue(new Error('boom'));
    await act(async () => {
      await result.current.confirmEmail('token');
    });
    expect(notify).toHaveBeenCalledWith('Ошибка подтверждения email');
  });

  it('setup2FA stores qr data and opens setup screen', async () => {
    api.setup2FA.mockResolvedValue({
      qr_code_url: 'https://qr',
      qr_code_base64: 'base64',
      secret: 'SECRET',
      backup_codes: ['a', 'b'],
    });
    await act(async () => {
      await result.current.setup2FA();
    });
    expect(update).toHaveBeenCalledWith({
      twoFactorSetup: {
        qrCodeUrl: 'https://qr',
        qrCodeBase64: 'base64',
        secret: 'SECRET',
        backupCodes: ['a', 'b'],
      },
      screen: 'twofa-setup',
    });
  });

  it('setup2FA notifies on failure', async () => {
    api.setup2FA.mockRejectedValue(new Error('boom'));
    await act(async () => {
      await result.current.setup2FA();
    });
    expect(update).not.toHaveBeenCalled();
    expect(notify).toHaveBeenCalledWith('Ошибка 2FA: boom');
  });

  it('setup2FA ignores missing 2fa fields', async () => {
    api.setup2FA.mockResolvedValue({
      qr_code_url: null,
      qr_code_base64: undefined,
    });
    await act(async () => {
      await result.current.setup2FA();
    });
    expect(update).toHaveBeenCalledWith({
      twoFactorSetup: {
        qrCodeUrl: '',
        qrCodeBase64: '',
        secret: '',
        backupCodes: [],
      },
      screen: 'twofa-setup',
    });
  });

  it('setup2FA handles null result from api', async () => {
    api.setup2FA.mockResolvedValue(null);
    await act(async () => {
      await result.current.setup2FA();
    });
    expect(update).not.toHaveBeenCalled();
    expect(notify).not.toHaveBeenCalled();
  });

  it('setup2FA inner catch notifies critical_session', async () => {
    api.createCriticalSession.mockResolvedValue('crit-1');
    api.setup2FA.mockRejectedValue(new Error('critical_session expired'));
    await act(async () => {
      await result.current.setup2FA();
    });
    expect(notify).toHaveBeenCalledWith('Сначала необходимо создать критическую сессию');
  });

  it('setup2FA inner catch notifies 2fa error', async () => {
    api.createCriticalSession.mockResolvedValue('crit-1');
    api.setup2FA.mockRejectedValue(new Error('2fa not available'));
    await act(async () => {
      await result.current.setup2FA();
    });
    expect(notify).toHaveBeenCalledWith('Не удалось настроить 2FA');
  });

  it('setup2FA outer catch notifies critical_session', async () => {
    api.createCriticalSession.mockRejectedValue(new Error('critical_session missing'));
    await act(async () => {
      await result.current.setup2FA();
    });
    expect(notify).toHaveBeenCalledWith('Требуется вход в систему для настройки 2FA');
  });

  it('setup2FA outer catch notifies generic session error', async () => {
    api.createCriticalSession.mockRejectedValue(new Error('network down'));
    await act(async () => {
      await result.current.setup2FA();
    });
    expect(notify).toHaveBeenCalledWith('Не удалось создать сессию для настройки 2FA');
  });

  it('confirm2FA notifies on success', async () => {
    api.confirm2FA.mockResolvedValue({ success: true });
    await act(async () => {
      await result.current.confirm2FA('123456', 'SECRET', ['backup']);
    });
    expect(api.confirm2FA).toHaveBeenCalledWith(
      '123456',
      'SECRET',
      ['backup'],
      'crit-1'
    );
    expect(api.createCriticalSession).toHaveBeenCalled();
    expect(update).toHaveBeenCalledWith({
      twoFactorSetup: null,
      screen: 'profile',
    });
    expect(notify).toHaveBeenCalledWith('2FA успешно настроена');
  });

  it('confirm2FA notifies with backend message', async () => {
    api.confirm2FA.mockResolvedValue({
      success: false,
      message: 'Неверный код',
    });
    await act(async () => {
      await result.current.confirm2FA('000000');
    });
    expect(notify).toHaveBeenCalledWith('Неверный код');
  });

  it('confirm2FA falls back to generic message', async () => {
    api.confirm2FA.mockResolvedValue({ success: false });
    await act(async () => {
      await result.current.confirm2FA('000000');
    });
    expect(notify).toHaveBeenCalledWith('Ошибка подтверждения 2FA');
  });

  it('confirm2FA notifies on failure', async () => {
    api.confirm2FA.mockRejectedValue(new Error('boom'));
    await act(async () => {
      await result.current.confirm2FA('000000');
    });
    expect(notify).toHaveBeenCalledWith('Не удалось подтвердить 2FA');
  });

  it('verify2FA completes login on success', async () => {
    api.verify2FA.mockResolvedValue({ status: 'ok' });
    await act(async () => {
      await result.current.verify2FA('temp', '123456', true);
    });
    expect(api.verify2FA).toHaveBeenCalledWith('temp', '123456', true);
    expect(update).toHaveBeenCalledWith({
      registered: true,
      guest: false,
      screen: 'home',
      twoFactorTempToken: null,
    });
  });

  it('verify2FA notifies on invalid code', async () => {
    api.verify2FA.mockResolvedValue({ status: 'bad' });
    await act(async () => {
      await result.current.verify2FA('temp', '000000');
    });
    expect(update).not.toHaveBeenCalled();
    expect(notify).toHaveBeenCalledWith('Неверный код 2FA');
  });

  it('verify2FA notifies on failure', async () => {
    api.verify2FA.mockRejectedValue(new Error('boom'));
    await act(async () => {
      await result.current.verify2FA('temp', '000000');
    });
    expect(notify).toHaveBeenCalledWith('Ошибка проверки 2FA');
  });

  it('disable2FA updates profile on success', async () => {
    api.disable2FA.mockResolvedValue({ success: true });
    await act(async () => {
      await result.current.disable2FA('123456');
    });
    expect(api.disable2FA).toHaveBeenCalledWith('123456', 'crit-1');
    expect(api.createCriticalSession).toHaveBeenCalled();
    expect(update).toHaveBeenCalledWith({
      profile: { ...state.profile, twoFactor: false },
    });
    expect(notify).toHaveBeenCalledWith('2FA отключена');
  });

  it('disable2FA notifies with backend message', async () => {
    api.disable2FA.mockResolvedValue({
      success: false,
      message: 'Неверный код',
    });
    await act(async () => {
      await result.current.disable2FA('000000');
    });
    expect(notify).toHaveBeenCalledWith('Неверный код');
  });

  it('disable2FA falls back to generic message', async () => {
    api.disable2FA.mockResolvedValue({ success: false });
    await act(async () => {
      await result.current.disable2FA('000000');
    });
    expect(notify).toHaveBeenCalledWith('Ошибка отключения 2FA');
  });

  it('disable2FA notifies on failure', async () => {
    api.disable2FA.mockRejectedValue(new Error('boom'));
    await act(async () => {
      await result.current.disable2FA('000000');
    });
    expect(notify).toHaveBeenCalledWith('Не удалось отключить 2FA');
  });

  it('load2FAStatus updates profile flags', async () => {
    api.load2FAStatus.mockResolvedValue({
      enabled: true,
      backup_codes_remaining: 3,
    });
    await act(async () => {
      await result.current.load2FAStatus();
    });
    expect(update).toHaveBeenCalledWith({
      profile: {
        ...state.profile,
        twoFactor: true,
        backupCodesRemaining: 3,
      },
    });
  });

  it('load2FAStatus ignores empty payload', async () => {
    api.load2FAStatus.mockResolvedValue(null);
    await act(async () => {
      await result.current.load2FAStatus();
    });
    expect(update).not.toHaveBeenCalled();
  });

  it('load2FAStatus swallows errors', async () => {
    api.load2FAStatus.mockRejectedValue(new Error('boom'));
    await act(async () => {
      await result.current.load2FAStatus();
    });
    expect(update).not.toHaveBeenCalled();
    expect(notify).not.toHaveBeenCalled();
  });

  it('doRegister uses generic message when error response has no message', async () => {
    setValue('regEmail', 'user@example.com');
    setValue('regPassword', 'secret123');
    setValue('regConfirm', 'secret123');
    setValue('regName', 'Test');
    setChecked('regConsent', true);
    setChecked('regConsentSpecial', true);
    api.register.mockResolvedValue({ status: 'error' });
    await act(async () => {
      await result.current.doRegister();
    });
    expect(notify).toHaveBeenCalledWith(expect.any(String));
  });

  it('doRegister uses generic message when thrown value has no message', async () => {
    setValue('regEmail', 'user@example.com');
    setValue('regPassword', 'secret123');
    setValue('regConfirm', 'secret123');
    setValue('regName', 'Test');
    setChecked('regConsent', true);
    setChecked('regConsentSpecial', true);
    api.register.mockRejectedValue({});
    await act(async () => {
      await result.current.doRegister();
    });
    expect(notify).toHaveBeenCalledWith(expect.any(String));
  });

  it('submitResetCode rejects missing reset code input', () => {
    document.getElementById('resetCode')?.remove();
    act(() => {
      result.current.submitResetCode();
    });
    expect(notify).toHaveBeenCalledWith(expect.any(String));
    expect(update).not.toHaveBeenCalled();
  });

  it('socialLogin uses generic message when thrown value has no message', () => {
    api.socialLogin.mockImplementation(() => {
      throw {};
    });
    act(() => {
      result.current.socialLogin('yandex');
    });
    expect(notify).toHaveBeenCalledWith(expect.any(String));
  });

  it('setup2FA uses Unknown error when setup rejection has no message', async () => {
    api.setup2FA.mockRejectedValue({});
    await act(async () => {
      await result.current.setup2FA();
    });
    expect(notify).toHaveBeenCalledWith(expect.stringContaining('Unknown error'));
  });

  it('setup2FA handles critical session rejection without message', async () => {
    api.createCriticalSession.mockRejectedValue({});
    await act(async () => {
      await result.current.setup2FA();
    });
    expect(notify).toHaveBeenCalledWith(expect.any(String));
  });
});
