import { useCallback } from 'react';
import * as api from '../services/api';
import { validatePassword } from '../utils/passwordPolicy';
import { t } from '../utils/i18n';

export function useProfileActions({
  state,
  notify,
  go,
  logout,
  code,
  setCode,
  setLoading,
  emailForm,
  setEmailForm,
  passwordForm,
  setPasswordForm,
  setPasswordErrors,
  setPasswordOpen,
  editForm,
  setEditForm,
  setEditOpen,
  setFriendModalOpen,
  saveProfile,
  loadProfile,
  disable2FA,
  changeEmail,
  changePassword,
}) {
  const openEditProfile = useCallback(() => {
    setEditForm({
      name: state.profile?.name || '',
      gender: state.profile?.gender || '',
      age: state.profile?.age ?? '',
      height: state.profile?.height_cm ?? '',
      weight: state.profile?.weight_kg ?? '',
    });
    setEditOpen(true);
  }, [state.profile, setEditForm, setEditOpen]);

  const handleSaveProfile = useCallback(async () => {
    setLoading(true);
    const ok = await saveProfile({
      full_name: editForm.name,
      gender: editForm.gender,
      age: Number(editForm.age) || 0,
      height_cm: Number(editForm.height) || 0,
      weight_kg: Number(editForm.weight) || 0,
    });
    setLoading(false);
    if (ok) {
      setEditOpen(false);
      await loadProfile();
    }
  }, [editForm, saveProfile, setLoading, setEditOpen, loadProfile]);

  const handleDeleteAccount = useCallback(() => {
    if (
      !window.confirm(
        t(
          'Вы уверены, что хотите удалить аккаунт? Это действие необратимо.',
          'Are you sure you want to delete your account? This action is irreversible.'
        )
      )
    ) {
      return;
    }
    api
      .deleteAccount()
      .then(async () => {
        await logout?.();
        notify(
          t(
            'Аккаунт удалён. Локальные данные очищены.',
            'Account deleted. Local data has been cleared.'
          )
        );
      })
      .catch(() => {
        notify('Ошибка удаления аккаунта');
      });
  }, [notify, logout]);

  const handleDisable2FA = useCallback(async () => {
    if (!code.trim()) {
      notify(t('Введите код из приложения', 'Enter code from app'));
      return;
    }
    setLoading(true);
    try {
      const res = await disable2FA(code.trim());
      if (res?.status === 'ok') {
        notify(t('2FA отключена', '2FA disabled'));
        setCode('');
      } else {
        notify(res?.message || t('Неверный код', 'Invalid code'));
      }
    } catch (e) {
      notify(e?.message || t('Ошибка отключения 2FA', '2FA disable error'));
    }
    setLoading(false);
  }, [code, setCode, disable2FA, notify, setLoading]);

  const handleSaveEmail = useCallback(async () => {
    if (!emailForm.email.trim() || !emailForm.password.trim()) {
      notify(t('Заполните email и пароль', 'Fill in email and password'));
      return;
    }
    setLoading(true);
    try {
      const data = await changeEmail(emailForm.email.trim(), emailForm.password);
      const ok = data === true || data?.status === 'ok';
      if (ok) {
        notify(t('Email изменён', 'Email changed'));
        setEmailForm({ email: '', password: '' });
        await loadProfile();
      } else {
        notify(data?.message || t('Ошибка смены email', 'Email change error'));
      }
    } catch (e) {
      notify(e?.message || t('Ошибка смены email', 'Email change error'));
    }
    setLoading(false);
  }, [emailForm, changeEmail, notify, setEmailForm, loadProfile, setLoading]);

  const openPasswordModal = useCallback(() => {
    setPasswordErrors({});
    setPasswordForm({ oldPassword: '', newPassword: '', confirmPassword: '' });
    setPasswordOpen(true);
  }, [setPasswordErrors, setPasswordForm, setPasswordOpen]);

  const closePasswordModal = useCallback(() => {
    setPasswordOpen(false);
    setPasswordErrors({});
  }, [setPasswordOpen, setPasswordErrors]);

  const handleSavePassword = useCallback(async () => {
    const next = {};
    if (!passwordForm.oldPassword.trim()) next.oldPassword = t('Укажите текущий пароль', 'Enter current password');
    const passwordError = validatePassword(passwordForm.newPassword);
    if (!passwordForm.newPassword) next.newPassword = t('Укажите новый пароль', 'Enter new password');
    else if (passwordError) next.newPassword = passwordError;
    if (!passwordForm.confirmPassword) next.confirmPassword = t('Подтвердите новый пароль', 'Confirm new password');
    else if (passwordForm.newPassword !== passwordForm.confirmPassword) next.confirmPassword = t('Пароли не совпадают', 'Passwords do not match');
    setPasswordErrors(next);
    if (Object.keys(next).length > 0) return;
    setLoading(true);
    const res = await changePassword(passwordForm);
    setLoading(false);
    if (res === null || res === true) {
      closePasswordModal();
      setPasswordForm({ oldPassword: '', newPassword: '', confirmPassword: '' });
      return;
    }
    if (res?.field) setPasswordErrors({ [res.field]: res.message });
    else setPasswordErrors({ form: res?.message || t('Не удалось сменить пароль', 'Failed to change password') });
  }, [
    passwordForm,
    validatePassword,
    t,
    setPasswordErrors,
    changePassword,
    closePasswordModal,
    setPasswordForm,
    setLoading,
  ]);

  const openFriendModal = useCallback(() => {
    setFriendModalOpen(true);
  }, [setFriendModalOpen]);

  const closeFriendModal = useCallback(() => {
    setFriendModalOpen(false);
  }, [setFriendModalOpen]);

  return {
    openEditProfile,
    handleSaveProfile,
    handleDeleteAccount,
    handleDisable2FA,
    handleSaveEmail,
    openPasswordModal,
    closePasswordModal,
    handleSavePassword,
    openFriendModal,
    closeFriendModal,
  };
}
