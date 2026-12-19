import { act, renderHook } from '@testing-library/react';
import { createElement } from 'react';
import { MemoryRouter, useLocation } from 'react-router-dom';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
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
  validateEmailFormat: vi.fn((email) => /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(String(email || '').trim())),
}));

const INPUT_IDS = [
  'loginEmail', 'loginPassword', 'regName', 'regEmail', 'regPassword', 'regConfirm',
  'regConsent', 'regConsentSpecial', 'resetEmail', 'resetCode', 'newPassword', 'newPasswordConfirm',
];

const state = { profile: { name: 'Имя' }, resetEmail: 'user@example.com', resetCode: '' };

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
  api.validateEmailFormat.mockImplementation((email) => /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(String(email || '').trim()));
  api.createCriticalSession.mockResolvedValue('crit-1');
  update = vi.fn();
  notify = vi.fn();
  onLogout = vi.fn();
  for (const id of INPUT_IDS) {
    const el = document.createElement('input');
    el.id = id;
    el.type = id.includes('Consent') ? 'checkbox' : 'text';
    document.body.appendChild(el);
  }
  result = renderHook(
    () => ({ ...useAuth({ state, update, notify, onLogout }), location: useLocation() }),
    { wrapper: Wrapper }
  ).result;
});

afterEach(() => {
  for (const id of INPUT_IDS) document.getElementById(id)?.remove();
});

describe('useAuth', () => {
  it('returns all auth callbacks', () => {
    expect(Object.keys(result.current).filter((key) => key !== 'location').sort()).toEqual([
      'confirm2FA','confirmEmail','continueAsGuest','disable2FA','doLogin','doRegister','forgotPassword',
      'load2FAStatus','logout','setup2FA','socialLogin','submitNewPassword','submitResetCode','submitResetEmail','verify2FA',
    ]);
  });

  it('doLogin returns field error when email invalid', async () => {
    let res;
    await act(async () => { res = await result.current.doLogin(); });
    expect(res.field).toBe('email');
    expect(api.login).not.toHaveBeenCalled();
  });

  it('doLogin returns password error when password missing', async () => {
    setValue('loginEmail', 'user@example.com');
    let res;
    await act(async () => { res = await result.current.doLogin(); });
    expect(res.field).toBe('password');
  });

  it('doLogin logs in and navigates home', async () => {
    setValue('loginEmail', ' user@example.com ');
    setValue('loginPassword', ' secret ');
    api.login.mockResolvedValue({ status: 'ok' });
    let res;
    await act(async () => { res = await result.current.doLogin(); });
    expect(res).toBeNull();
    expect(api.login).toHaveBeenCalledWith('user@example.com', 'secret');
    expect(update).toHaveBeenCalledWith(expect.objectContaining({ authenticated: true, screen: 'home' }));
    expect(result.current.location.pathname).toBe('/home');
  });

  it('doLogin returns backend not-registered error as email field', async () => {
    setValue('loginEmail', 'user@example.com');
    setValue('loginPassword', 'secret');
    api.login.mockRejectedValue(Object.assign(new Error('Email не зарегистрирован'), { status: 401, serverMessage: 'Email не зарегистрирован' }));
    let res;
    await act(async () => { res = await result.current.doLogin(); });
    expect(res.field).toBe('email');
    expect(res.message).toMatch(/не зарегистр/i);
  });

  it('doLogin returns password field for wrong credentials', async () => {
    setValue('loginEmail', 'user@example.com');
    setValue('loginPassword', 'secret');
    api.login.mockRejectedValue(Object.assign(new Error('Неверный email или пароль'), { status: 401, serverMessage: 'Неверный email или пароль' }));
    let res;
    await act(async () => { res = await result.current.doLogin(); });
    expect(res.field).toBe('password');
  });

  it('doLogin returns form error when credentials rejected without message', async () => {
    setValue('loginEmail', 'user@example.com');
    setValue('loginPassword', 'secret');
    api.login.mockResolvedValue({ status: 'error' });
    let res;
    await act(async () => { res = await result.current.doLogin(); });
    expect(res.field).toBe('form');
  });

  it('logout resets state, clears cache and navigates to login', async () => {
    localStorage.setItem('fitpulse-merged-v1', '{"profileName":"Test"}');
    localStorage.setItem('extra-key', 'value');
    sessionStorage.setItem('session-key', 'value');
    await act(async () => { await result.current.logout(); });
    expect(api.logout).toHaveBeenCalled();
    expect(onLogout).toHaveBeenCalledTimes(1);
    expect(localStorage.getItem('fitpulse-merged-v1')).toBeNull();
    expect(localStorage.getItem('extra-key')).toBeNull();
    expect(sessionStorage.getItem('session-key')).toBeNull();
    expect(update).toHaveBeenCalledWith({ registered: false, guest: false, authenticated: false, profileLoaded: true, screen: 'login' });
    expect(result.current.location.pathname).toBe('/login');
  });

  it('logout clears cache even when backend fails', async () => {
    api.logout.mockRejectedValue(new Error('network down'));
    localStorage.setItem('fitpulse-merged-v1', '{"profileName":"Test"}');
    await act(async () => { await result.current.logout(); });
    expect(localStorage.getItem('fitpulse-merged-v1')).toBeNull();
    expect(result.current.location.pathname).toBe('/login');
  });

  it('doRegister returns error when fields are empty', async () => {
    let res;
    await act(async () => { res = await result.current.doRegister(); });
    expect(res.field).toBe('name');
    expect(api.register).not.toHaveBeenCalled();
  });

  it('doRegister returns email error for invalid email', async () => {
    setValue('regName', 'Test');
    setValue('regEmail', 'invalid');
    let res;
    await act(async () => { res = await result.current.doRegister(); });
    expect(res.field).toBe('email');
  });

  it('doRegister returns confirm error when passwords mismatch', async () => {
    setValue('regName', 'Test');
    setValue('regEmail', 'user@example.com');
    setValue('regPassword', 'Xj7#mQ2!vR');
    setValue('regConfirm', 'Different1!');
    let res;
    await act(async () => { res = await result.current.doRegister(); });
    expect(res.field).toBe('confirm');
  });

  it('doRegister returns password error for weak password', async () => {
    setValue('regName', 'Test');
    setValue('regEmail', 'user@example.com');
    setValue('regPassword', '123');
    setValue('regConfirm', '123');
    let res;
    await act(async () => { res = await result.current.doRegister(); });
    expect(res.field).toBe('password');
  });

  it('doRegister returns consent errors', async () => {
    setValue('regName', 'Test');
    setValue('regEmail', 'user@example.com');
    setValue('regPassword', 'Xj7#mQ2!vR');
    setValue('regConfirm', 'Xj7#mQ2!vR');
    let res;
    await act(async () => { res = await result.current.doRegister(); });
    expect(res.field).toBe('consent');
  });

  it('doRegister returns special consent error', async () => {
    setValue('regName', 'Test');
    setValue('regEmail', 'user@example.com');
    setValue('regPassword', 'Xj7#mQ2!vR');
    setValue('regConfirm', 'Xj7#mQ2!vR');
    setChecked('regConsent', true);
    let res;
    await act(async () => { res = await result.current.doRegister(); });
    expect(res.field).toBe('consentSpecial');
  });

  it('doRegister success navigates to login and notifies', async () => {
    setValue('regName', 'Test');
    setValue('regEmail', 'user@example.com');
    setValue('regPassword', 'Xj7#mQ2!vR');
    setValue('regConfirm', 'Xj7#mQ2!vR');
    setChecked('regConsent', true);
    setChecked('regConsentSpecial', true);
    api.register.mockResolvedValue({ status: 'ok' });
    let res;
    await act(async () => { res = await result.current.doRegister(); });
    expect(res).toBeNull();
    expect(api.register).toHaveBeenCalledWith('user@example.com', 'Xj7#mQ2!vR', 'Test');
    expect(result.current.location.pathname).toBe('/login');
    expect(notify).toHaveBeenCalled();
  });

  it('doRegister maps 409 to email error', async () => {
    setValue('regName', 'Test');
    setValue('regEmail', 'user@example.com');
    setValue('regPassword', 'Xj7#mQ2!vR');
    setValue('regConfirm', 'Xj7#mQ2!vR');
    setChecked('regConsent', true);
    setChecked('regConsentSpecial', true);
    api.register.mockRejectedValue(Object.assign(new Error('conflict'), { status: 409 }));
    let res;
    await act(async () => { res = await result.current.doRegister(); });
    expect(res.field).toBe('email');
  });

  it('doRegister maps 500 to form error', async () => {
    setValue('regName', 'Test');
    setValue('regEmail', 'user@example.com');
    setValue('regPassword', 'Xj7#mQ2!vR');
    setValue('regConfirm', 'Xj7#mQ2!vR');
    setChecked('regConsent', true);
    setChecked('regConsentSpecial', true);
    api.register.mockRejectedValue(Object.assign(new Error('Internal error'), { status: 500, serverMessage: 'Internal error' }));
    let res;
    await act(async () => { res = await result.current.doRegister(); });
    expect(res.field).toBe('form');
  });

  it('forgotPassword moves to reset step and navigates to /reset', () => {
    act(() => { result.current.forgotPassword(); });
    expect(update).toHaveBeenCalledWith({ screen: 'reset', resetStep: 0 });
    expect(result.current.location.pathname).toBe('/reset');
  });

  it('submitResetEmail rejects invalid email', async () => {
    let res;
    await act(async () => { res = await result.current.submitResetEmail('bad'); });
    expect(res).toMatch(/email/i);
    expect(api.submitResetEmail).not.toHaveBeenCalled();
  });

  it('submitResetEmail sends code and advances step', async () => {
    api.submitResetEmail.mockResolvedValue({});
    let res;
    await act(async () => { res = await result.current.submitResetEmail('user@example.com'); });
    expect(res).toBeNull();
    expect(api.submitResetEmail).toHaveBeenCalledWith('user@example.com');
    expect(update).toHaveBeenCalledWith({ resetEmail: 'user@example.com', resetStep: 1 });
  });

  it('submitResetEmail returns backend message on failure', async () => {
    api.submitResetEmail.mockRejectedValue(Object.assign(new Error('Email не зарегистрирован'), { serverMessage: 'Email не зарегистрирован' }));
    let res;
    await act(async () => { res = await result.current.submitResetEmail('user@example.com'); });
    expect(res).toMatch(/не зарегистр/i);
  });

  it('submitResetCode rejects non-6-digit code', () => {
    const res = result.current.submitResetCode('123');
    expect(res).toMatch(/6/);
  });

  it('submitResetCode advances to password step', () => {
    let res;
    act(() => { res = result.current.submitResetCode('123456'); });
    expect(res).toBeNull();
    expect(update).toHaveBeenCalledWith({ resetCode: '123456', resetStep: 2 });
  });

  it('submitNewPassword validates password policy', async () => {
    let res;
    await act(async () => { res = await result.current.submitNewPassword('123', '123', '123456'); });
    expect(res.field).toBe('password');
  });

  it('submitNewPassword validates confirmation', async () => {
    let res;
    await act(async () => { res = await result.current.submitNewPassword('Xj7#mQ2!vR', 'Xj7#mQ2!vX', '123456'); });
    expect(res.field).toBe('confirm');
  });

  it('submitNewPassword validates code format', async () => {
    let res;
    await act(async () => { res = await result.current.submitNewPassword('Xj7#mQ2!vR', 'Xj7#mQ2!vR', '12ab'); });
    expect(res.field).toBe('code');
  });

  it('submitNewPassword saves new password', async () => {
    api.submitNewPassword.mockResolvedValue({ status: 'ok' });
    let res;
    await act(async () => { res = await result.current.submitNewPassword('Xj7#mQ2!vR', 'Xj7#mQ2!vR', '123456'); });
    expect(res).toBeNull();
    expect(api.submitNewPassword).toHaveBeenCalledWith('user@example.com', '123456', 'Xj7#mQ2!vR');
    expect(notify).toHaveBeenCalled();
  });

  it('submitNewPassword maps backend code error', async () => {
    api.submitNewPassword.mockRejectedValue(Object.assign(new Error('Неверный или истёкший код'), { serverMessage: 'Неверный или истёкший код' }));
    let res;
    await act(async () => { res = await result.current.submitNewPassword('Xj7#mQ2!vR', 'Xj7#mQ2!vR', '123456'); });
    expect(res.field).toBe('code');
  });

  it('confirmEmail returns ok', async () => {
    api.confirmEmail.mockResolvedValue({ status: 'ok' });
    let res;
    await act(async () => { res = await result.current.confirmEmail('token'); });
    expect(res.status).toBe('ok');
  });

  it('confirmEmail returns error message', async () => {
    api.confirmEmail.mockRejectedValue(new Error('bad'));
    let res;
    await act(async () => { res = await result.current.confirmEmail('token'); });
    expect(res.status).toBe('error');
    expect(res.message).toBeTruthy();
  });
});
