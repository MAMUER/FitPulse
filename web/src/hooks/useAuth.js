import { useCallback } from 'react';
import { useNavigate } from 'react-router-dom';
import * as api from '../services/api';
import { t } from '../utils/i18n';
import { validatePassword } from '../utils/passwordPolicy';
import { containsProfanity } from '../utils/profanity';

export function useAuth({ state, update, notify, onLogout }) {
  const navigate = useNavigate();

  const doLogin = useCallback(async () => {
    const email = document.getElementById('loginEmail')?.value.trim();
    const pass = document.getElementById('loginPassword')?.value.trim();
    if (!email || !pass) {
      notify('Неверный email или пароль');
      return;
    }
    try {
      const data = await api.login(email, pass);
      if (data?.status !== 'ok') {
        notify('Неверный email или пароль');
        return;
      }
      update({
        profile: { ...state.profile, email, password: pass },
        registered: true,
        guest: false,
        authenticated: true,
        screen: 'home',
      });
      void navigate('/home');
    } catch {
      notify('Неверный email или пароль');
    }
  }, [state.profile, update, notify, navigate]);

  const logout = useCallback(async () => {
    try {
      await api.logout();
    } catch {}
    try {
      localStorage.clear();
    } catch {}
    try {
      sessionStorage.clear();
    } catch {}
    try {
      if (typeof caches !== 'undefined') {
        const keys = await caches.keys();
        await Promise.all(keys.map((key) => caches.delete(key)));
      }
    } catch {}
    onLogout?.();
    update({
      registered: false,
      guest: false,
      authenticated: false,
      profileLoaded: true,
      screen: 'login',
    });
    void navigate('/login', { replace: true });
  }, [update, navigate, onLogout]);

  const doRegister = useCallback(async () => {
    const email = document.getElementById('regEmail')?.value.trim();
    const pass = document.getElementById('regPassword')?.value;
    const confirm = document.getElementById('regConfirm')?.value;
    const fullName =
      document.getElementById('regName')?.value.trim() ||
      email?.split('@')[0] ||
      '';
    if (!email || !pass || !confirm) {
      notify('Заполните все поля');
      return;
    }
    const emailLooksValid =
      email.indexOf('@') > 0 &&
      email.includes('.') &&
      !/\s/.test(email);
    if (!emailLooksValid) {
      notify('Введите корректный email');
      return;
    }
    if (pass !== confirm) {
      notify('Пароли не совпадают');
      return;
    }
    const passwordError = validatePassword(pass);
    if (passwordError) {
      notify(passwordError);
      return;
    }
    if (containsProfanity(fullName)) {
      notify('Имя содержит недопустимые слова');
      return;
    }
    if (!document.getElementById('regConsent')?.checked) {
      notify('Подтвердите согласие с документами.');
      return;
    }
    if (!document.getElementById('regConsentSpecial')?.checked) {
      notify('Подтвердите согласие на обработку специальных категорий данных.');
      return;
    }
    try {
      const data = await api.register(email, pass, fullName);
      if (data?.status !== 'ok') {
        const raw = typeof data?._raw === 'string' ? data._raw : '';
        if (/already exists/i.test(raw)) {
          notify('Пользователь с такой почтой уже зарегистрирован');
          return;
        }
        notify(data?.message || 'Ошибка регистрации');
        return;
      }
      update({
        guest: false,
        registrationData: { email, password: pass, confirm, code: '' },
        profile: { ...state.profile, email },
        screen: 'login',
      });
      void navigate('/login');
      notify(
        data?.message ||
          'Регистрация успешна. Проверьте почту и подтвердите email по ссылке из письма, затем войдите.'
      );
    } catch (e) {
      if (e?.status === 409 || /already exists/i.test(e?.message || '')) {
        notify('Пользователь с такой почтой уже зарегистрирован. Войдите или восстановите пароль.');
        return;
      }
      if (e?.status === 400) {
        notify('Проверьте данные регистрации');
        return;
      }
      if (e?.status === 429) {
        notify('Слишком много попыток. Подождите немного и попробуйте снова.');
        return;
      }
      notify('Ошибка регистрации. Попробуйте ещё раз.');
    }
  }, [state.profile, update, notify, navigate]);

  const forgotPassword = useCallback(() => {
    update({ screen: 'reset', resetStep: 0 });
    void navigate('/reset');
  }, [update, navigate]);

  const submitResetEmail = useCallback(async () => {
    const email = document.getElementById('resetEmail')?.value.trim();
    const emailLooksValid =
      email.indexOf('@') > 0 &&
      email.includes('.') &&
      !/\s/.test(email);
    if (!emailLooksValid) {
      notify(t('Введите корректный email', 'Enter a valid email'));
      return;
    }
    try {
      await api.submitResetEmail(email);
      update({ resetEmail: email, resetStep: 1 });
      notify(t('Код отправлен на email', 'Code sent to email'));
    } catch {
      notify(
        t(
          'Не удалось отправить код. Проверьте, что email зарегистрирован.',
          'Failed to send code. Make sure the email is registered.'
        )
      );
    }
  }, [update, notify]);

  const submitResetCode = useCallback(() => {
    const code = document.getElementById('resetCode')?.value.trim();
    if (!/^\d{6}$/.test(code || '')) {
      notify(t('Код должен состоять из 6 цифр', 'Code must be 6 digits'));
      return;
    }
    update({ resetStep: 2 });
  }, [update, notify]);

  const submitNewPassword = useCallback(async () => {
    const pass = document.getElementById('newPassword')?.value || '';
    const confirmPass =
      document.getElementById('newPasswordConfirm')?.value || '';
    const passwordError = validatePassword(pass);
    if (passwordError) {
      notify(passwordError);
      return;
    }
    if (pass !== confirmPass) {
      notify('Пароли не совпадают');
      return;
    }
    try {
      await api.submitNewPassword(
        state.resetEmail,
        document.getElementById('resetCode')?.value.trim(),
        pass
      );
      update({
        profile: { ...state.profile, password: pass },
        screen: 'login',
      });
      notify('Пароль изменён. Теперь можно войти.');
    } catch {
      notify('Ошибка сброса пароля');
    }
  }, [state.profile, state.resetEmail, update, notify]);

  const continueAsGuest = useCallback(() => {
    void navigate('/login');
  }, [navigate]);

  const socialLogin = useCallback(
    (provider) => {
      let redirect = '';
      try {
        const result = api.socialLogin(provider);
        redirect = result?.redirect ?? '';
      } catch (error) {
        notify(error?.message || 'Этот способ входа пока не настроен.');
        return;
      }
      if (!redirect) {
        notify('Этот способ входа пока не настроен.');
        return;
      }
      window.location.assign(redirect);
    },
    [notify]
  );

  const confirmEmail = useCallback(
    async (token) => {
      try {
        const data = await api.confirmEmail(token);
        if (data?.status === 'ok' || data?.user_id) {
          notify('Email подтверждён. Теперь можно войти.');
          return { status: 'ok', ...(data || {}) };
        }
        const message = data?.message || 'Ошибка подтверждения';
        notify(message);
        return { status: 'error', message };
      } catch (e) {
        const message = e?.serverMessage || e?.message || 'Ошибка подтверждения email';
        notify(message);
        return { status: 'error', message };
      }
    },
    [notify]
  );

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
          notify('Сначала необходимо создать критическую сессию');
        } else if (msg.includes('2fa')) {
          notify('Не удалось настроить 2FA');
        } else {
          notify(`Ошибка 2FA: ${msg}`);
        }
      }
    } catch (outerErr) {
      const msg = outerErr?.message || 'Unknown error';
      if (msg.includes('critical_session') || msg.includes('401')) {
        notify('Требуется вход в систему для настройки 2FA');
      } else {
        notify('Не удалось создать сессию для настройки 2FA');
      }
    }
  }, [update, notify]);

  const confirm2FA = useCallback(
    async (passcode, tempSecret, backupCodes) => {
      try {
        const criticalToken = await api.createCriticalSession();
        const data = await api.confirm2FA(
          passcode,
          tempSecret,
          backupCodes,
          criticalToken
        );
        if (data?.success) {
          notify('2FA успешно настроена');
          update({ twoFactorSetup: null, screen: 'profile' });
        } else {
          notify(data?.message || 'Ошибка подтверждения 2FA');
        }
      } catch {
        notify('Не удалось подтвердить 2FA');
      }
    },
    [update, notify]
  );

  const verify2FA = useCallback(
    async (tempToken, passcode, isBackupCode = false) => {
      try {
        const data = await api.verify2FA(tempToken, passcode, isBackupCode);
        if (data?.status === 'ok') {
          update({
            registered: true,
            guest: false,
            screen: 'home',
            twoFactorTempToken: null,
          });
        } else {
          notify('Неверный код 2FA');
        }
      } catch {
        notify('Ошибка проверки 2FA');
      }
    },
    [update, notify]
  );

  const disable2FA = useCallback(
    async (passcode) => {
      try {
        const criticalToken = await api.createCriticalSession();
        const data = await api.disable2FA(passcode, criticalToken);
        if (data?.success) {
          update({ profile: { ...state.profile, twoFactor: false } });
          notify('2FA отключена');
        } else {
          notify(data?.message || 'Ошибка отключения 2FA');
        }
      } catch {
        notify('Не удалось отключить 2FA');
      }
    },
    [state.profile, update, notify]
  );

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
    } catch {
    }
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
