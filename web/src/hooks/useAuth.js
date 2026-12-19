import { useCallback, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import * as api from '../services/api';
import { setSessionExpiredHandler } from '../utils/backendRequest';
import { t } from '../utils/i18n';
import { validatePassword } from '../utils/passwordPolicy';
import { containsProfanity } from '../utils/profanity';

function readValue(id) {
  return document.getElementById(id)?.value ?? '';
}

function readTrimmed(id) {
  return readValue(id).trim();
}

function fieldError(field, message) {
  return { field, message };
}

function formError(message) {
  return { field: 'form', message };
}

function lowerEmail(value) {
  return String(value || '').trim().toLowerCase();
}

function isEmailValid(email) {
  return api.validateEmailFormat(email);
}

function isResetCodeValid(code) {
  return /^\d{6}$/.test(String(code || '').trim());
}

function loginErrorFromException(e) {
  const msg = e?.serverMessage || e?.message || t('Неверный email или пароль', 'Invalid email or password');
  const lower = String(msg).toLowerCase();
  if (lower.includes('не зарегистр') || lower.includes('not registered')) {
    return fieldError('email', msg);
  }
  if (
    lower.includes('парол') ||
    lower.includes('credential') ||
    lower.includes('подтвержд') ||
    lower.includes('unauthorized')
  ) {
    return fieldError('password', msg);
  }
  return formError(msg);
}

function registerErrorFromException(e) {
  const msg = e?.serverMessage || e?.message || t('Ошибка регистрации. Попробуйте ещё раз.', 'Registration failed. Please try again.');
  const lower = String(msg).toLowerCase();
  if (e?.status === 409 || lower.includes('already exists') || lower.includes('уже зарегистр')) {
    return fieldError('email', t('Пользователь с такой почтой уже зарегистрирован', 'A user with this email is already registered'));
  }
  if (e?.status === 429) {
    return formError(t('Слишком много попыток. Подождите немного и попробуйте снова.', 'Too many attempts. Please wait and try again.'));
  }
  if (e?.status === 400) {
    if (lower.includes('email')) return fieldError('email', msg);
    if (lower.includes('парол')) return fieldError('password', msg);
    return formError(msg);
  }
  return formError(msg);
}

function resetErrorFromException(e) {
  const message = e?.serverMessage || e?.message || t('Ошибка сброса пароля', 'Password reset error');
  const lower = String(message).toLowerCase();
  if (lower.includes('код')) return fieldError('code', message);
  if (lower.includes('парол')) return fieldError('password', message);
  if (lower.includes('email') || lower.includes('почт') || lower.includes('зарегистр')) return fieldError('email', message);
  return formError(message);
}

function validateRegisterInput(input) {
  if (!input.fullName.trim()) return fieldError('name', t('Укажите имя', 'Enter your name'));
  if (!input.email) return fieldError('email', t('Укажите email', 'Enter email'));
  if (!isEmailValid(input.email)) return fieldError('email', t('Введите корректный email', 'Enter a valid email'));
  if (!input.pass) return fieldError('password', t('Укажите пароль', 'Enter password'));
  const passwordError = validatePassword(input.pass);
  if (passwordError) return fieldError('password', passwordError);
  if (!input.confirm) return fieldError('confirm', t('Подтвердите пароль', 'Confirm password'));
  if (input.pass !== input.confirm) return fieldError('confirm', t('Пароли не совпадают', 'Passwords do not match'));
  if (containsProfanity(input.fullName)) return fieldError('name', t('Имя содержит недопустимые слова', 'Name contains inappropriate words'));
  if (!input.consent) return fieldError('consent', t('Подтвердите согласие с документами.', 'Please accept the terms.'));
  if (!input.consentSpecial) return fieldError('consentSpecial', t('Подтвердите согласие на обработку специальных категорий данных.', 'Please consent to special category data processing.'));
  return null;
}

function readRegisterInput(arg) {
  const email = lowerEmail(arg?.email ?? readTrimmed('regEmail'));
  const pass = String(arg?.password ?? readValue('regPassword'));
  const confirm = String(arg?.confirm ?? readValue('regConfirm'));
  const fullNameRaw = arg?.fullName ?? (readTrimmed('regName') || email.split('@')[0] || '');
  const fullName = String(fullNameRaw).trim();
  const consent = arg?.consent ?? Boolean(document.getElementById('regConsent')?.checked);
  const consentSpecial = arg?.consentSpecial ?? Boolean(document.getElementById('regConsentSpecial')?.checked);
  return { email, pass, confirm, fullName, consent, consentSpecial };
}

export function useAuth({ state, update, notify, onLogout }) {
  const navigate = useNavigate();

  useEffect(() => {
    setSessionExpiredHandler(() => {
      onLogout?.();
      update({
        registered: false,
        guest: false,
        authenticated: false,
        profileLoaded: true,
        screen: 'login',
      });
      notify?.(
        t(
          'Сессия истекла. Войдите снова.',
          'Session expired. Please sign in again.'
        )
      );
      void navigate('/login', { replace: true });
    });
    return () => setSessionExpiredHandler(null);
  }, [update, notify, onLogout, navigate]);

  const doLogin = useCallback(async (arg) => {
    const email = lowerEmail(arg?.email ?? readTrimmed('loginEmail'));
    const pass = String(arg?.password ?? readValue('loginPassword')).trim();
    if (!isEmailValid(email)) {
      return fieldError('email', t('Введите корректный email', 'Enter a valid email'));
    }
    if (!pass.trim()) {
      return fieldError('password', t('Укажите пароль', 'Enter password'));
    }
    try {
      const data = await api.login(email, pass);
      if (data?.status !== 'ok') {
        return formError(t('Неверный email или пароль', 'Invalid email or password'));
      }
      update({
        profile: { ...state.profile, email, password: pass },
        registered: true,
        guest: false,
        authenticated: true,
        screen: 'home',
      });
      void navigate('/home');
      return null;
    } catch (e) {
      return loginErrorFromException(e);
    }
  }, [state.profile, update, navigate]);

  const logout = useCallback(async () => {
    try {
      await api.logout();
    } catch {}
    try { localStorage.clear(); } catch {}
    try { sessionStorage.clear(); } catch {}
    try {
      if (typeof caches !== 'undefined') {
        const keys = await caches.keys();
        await Promise.all(keys.map((key) => caches.delete(key)));
      }
    } catch {}
    onLogout?.();
    update({ registered: false, guest: false, authenticated: false, profileLoaded: true, screen: 'login' });
    void navigate('/login', { replace: true });
  }, [update, navigate, onLogout]);

  const doRegister = useCallback(async (arg) => {
    const input = readRegisterInput(arg);
    const validationError = validateRegisterInput(input);
    if (validationError) return validationError;
    try {
      const data = await api.register(input.email, input.pass, input.fullName);
      if (data?.status !== 'ok') {
        const raw = typeof data?._raw === 'string' ? data._raw : '';
        if (/already exists/i.test(raw)) {
          return fieldError('email', t('Пользователь с такой почтой уже зарегистрирован', 'A user with this email is already registered'));
        }
        return formError(data?.message || t('Ошибка регистрации', 'Registration error'));
      }
      update({
        guest: false,
        registrationData: { email: input.email, password: input.pass, confirm: input.confirm, code: '' },
        profile: { ...state.profile, email: input.email },
        screen: 'login',
      });
      void navigate('/login');
      notify(
        data?.message ||
          t('Регистрация успешна. Проверьте почту и подтвердите email по ссылке из письма, затем войдите.', 'Registration successful. Check your email and confirm it, then sign in.')
      );
      return null;
    } catch (e) {
      return registerErrorFromException(e);
    }
  }, [state.profile, update, notify, navigate]);

  const forgotPassword = useCallback(() => {
    update({ screen: 'reset', resetStep: 0 });
    void navigate('/reset');
  }, [update, navigate]);

  const submitResetEmail = useCallback(async (emailArg) => {
    const email = lowerEmail(emailArg ?? readTrimmed('resetEmail'));
    if (!isEmailValid(email)) {
      return t('Введите корректный email', 'Enter a valid email');
    }
    try {
      await api.submitResetEmail(email);
      update({ resetEmail: email, resetStep: 1 });
      notify(t('Код отправлен на email', 'Code sent to email'));
      return null;
    } catch (e) {
      return e?.serverMessage || e?.message || t('Не удалось отправить код', 'Failed to send code');
    }
  }, [update, notify]);

  const submitResetCode = useCallback((codeArg) => {
    const code = String(codeArg ?? readTrimmed('resetCode')).trim();
    if (!isResetCodeValid(code)) {
      return t('Код должен состоять из 6 цифр', 'Code must be 6 digits');
    }
    update({ resetCode: code, resetStep: 2 });
    return null;
  }, [update]);

  const submitNewPassword = useCallback(async (passArg, confirmArg, codeArg) => {
    const pass = String(passArg ?? readValue('newPassword'));
    const confirmPass = String(confirmArg ?? readValue('newPasswordConfirm'));
    const code = String(codeArg ?? state.resetCode ?? readTrimmed('resetCode')).trim();
    const passwordError = validatePassword(pass);
    if (passwordError) return fieldError('password', passwordError);
    if (pass !== confirmPass) return fieldError('confirm', t('Пароли не совпадают', 'Passwords do not match'));
    if (!isResetCodeValid(code)) return fieldError('code', t('Код должен состоять из 6 цифр', 'Code must be 6 digits'));
    try {
      await api.submitNewPassword(state.resetEmail, code, pass);
      update({ profile: { ...state.profile, password: pass }, screen: 'login', resetStep: 0, resetCode: '' });
      notify(t('Пароль изменён. Теперь можно войти.', 'Password changed. You can now sign in.'));
      return null;
    } catch (e) {
      return resetErrorFromException(e);
    }
  }, [state.profile, state.resetEmail, state.resetCode, update, notify]);

  const continueAsGuest = useCallback(() => {
    void navigate('/login');
  }, [navigate]);

  const socialLogin = useCallback((provider) => {
    let redirect = '';
    try {
      const result = api.socialLogin(provider);
      redirect = result?.redirect ?? '';
    } catch (error) {
      notify(error?.message || t('Этот способ входа пока не настроен.', 'This sign-in method is not configured yet.'));
      return;
    }
    if (!redirect) {
      notify(t('Этот способ входа пока не настроен.', 'This sign-in method is not configured yet.'));
      return;
    }
    window.location.assign(redirect);
  }, [notify]);

  const confirmEmail = useCallback(async (token) => {
    try {
      const data = await api.confirmEmail(token);
      if (data?.status === 'ok' || data?.user_id) {
        notify(t('Email подтверждён. Теперь можно войти.', 'Email confirmed. You can now sign in.'));
        const result = Object.assign({}, data);
        result.status = 'ok';
        return result;
      }
      const message = data?.message || t('Ошибка подтверждения', 'Confirmation error');
      notify(message);
      return { status: 'error', message };
    } catch (e) {
      const message = e?.serverMessage || e?.message || t('Ошибка подтверждения email', 'Email confirmation error');
      notify(message);
      return { status: 'error', message };
    }
  }, [notify]);

  const setup2FA = useCallback(async () => {
    try {
      const criticalToken = await api.createCriticalSession();
      try {
        const data = await api.setup2FA(criticalToken);
        if (data) {
          update({
            twoFactorSetup: {
              qrCodeUrl: data.qr_code_url || '',
              qrCodeBase64: data.qr_code_base64 || '',
              secret: data.secret || '',
              backupCodes: data.backup_codes || [],
            },
            screen: 'twofa-setup',
          });
        }
      } catch (innerErr) {
        const msg = innerErr?.message || 'Unknown error';
        if (msg.includes('critical_session')) {
          notify(t('Сначала необходимо создать критическую сессию', 'A critical session is required first'));
        } else if (msg.includes('2fa')) {
          notify(t('Не удалось настроить 2FA', 'Failed to set up 2FA'));
        } else {
          notify(t(`Ошибка 2FA: ${msg}`, `2FA error: ${msg}`));
        }
      }
    } catch (outerErr) {
      const msg = outerErr?.message || 'Unknown error';
      if (msg.includes('critical_session') || msg.includes('401')) {
        notify(t('Требуется вход в систему для настройки 2FA', 'Sign in is required to set up 2FA'));
      } else {
        notify(t('Не удалось создать сессию для настройки 2FA', 'Failed to create a session for 2FA setup'));
      }
    }
  }, [update, notify]);

  const confirm2FA = useCallback(async (passcode, tempSecret, backupCodes) => {
    try {
      const criticalToken = await api.createCriticalSession();
      const data = await api.confirm2FA(passcode, tempSecret, backupCodes, criticalToken);
      if (data?.success) {
        notify(t('2FA успешно настроена', '2FA enabled successfully'));
        update({ twoFactorSetup: null, screen: 'profile' });
      } else {
        notify(data?.message || t('Ошибка подтверждения 2FA', '2FA confirmation error'));
      }
    } catch {
      notify(t('Не удалось подтвердить 2FA', 'Failed to confirm 2FA'));
    }
  }, [update, notify]);

  const verify2FA = useCallback(async (tempToken, passcode, isBackupCode = false) => {
    try {
      const data = await api.verify2FA(tempToken, passcode, isBackupCode);
      if (data?.status === 'ok') {
        update({ registered: true, guest: false, screen: 'home', twoFactorTempToken: null });
      } else {
        notify(t('Неверный код 2FA', 'Invalid 2FA code'));
      }
    } catch {
      notify(t('Ошибка проверки 2FA', '2FA verification error'));
    }
  }, [update, notify]);

  const disable2FA = useCallback(async (passcode) => {
    try {
      const criticalToken = await api.createCriticalSession();
      const data = await api.disable2FA(passcode, criticalToken);
      if (data?.success) {
        update({ profile: { ...state.profile, twoFactor: false } });
        notify(t('2FA отключена', '2FA disabled'));
      } else {
        notify(data?.message || t('Ошибка отключения 2FA', '2FA disable error'));
      }
    } catch {
      notify(t('Не удалось отключить 2FA', 'Failed to disable 2FA'));
    }
  }, [state.profile, update, notify]);

  const load2FAStatus = useCallback(async () => {
    try {
      const data = await api.load2FAStatus();
      if (data) {
        update({
          profile: {
            ...state.profile,
            twoFactor: data.enabled,
            backupCodesRemaining: data.backup_codes_remaining,
          },
        });
      }
    } catch {}
  }, [state.profile, update]);

  return {
    doLogin,
    logout,
    doRegister,
    forgotPassword,
    submitResetEmail,
    submitResetCode,
    submitNewPassword,
    continueAsGuest,
    socialLogin,
    confirmEmail,
    setup2FA,
    confirm2FA,
    verify2FA,
    disable2FA,
    load2FAStatus,
  };
}
